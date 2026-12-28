package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/go-nethernet"
	"github.com/df-mc/go-nethernet/endpoint"
	"github.com/google/uuid"
	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Listener is a source for connections that may be listened on by a Server using Server.listen. Proxies can use this to
// provide players from a different source.
type Listener interface {
	// Accept blocks until the next connection is established and returns it. An error is returned if the Listener was
	// closed using Close.
	Accept() (session.Conn, error)
	// Disconnect disconnects a connection from the Listener with a reason.
	Disconnect(conn session.Conn, reason string) error
	io.Closer
}

// importPrivateKey reads a PEM file containing a P-384 [ecdsa.PrivateKey] and
// returns it for use by the NetherNet listener.
func importPrivateKey(path string) (*ecdsa.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err // already wrapped in os.PathError
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("invalid PEM block")
	}
	var key *ecdsa.PrivateKey
	switch block.Type {
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
	case "PRIVATE KEY":
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		var ok bool
		key, ok = parsed.(*ecdsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("must be *ecdsa.PrivateKey: %T", parsed)
		}
	default:
		return nil, fmt.Errorf("invalid block type: %s", block.Type)
	}
	if key.Curve != elliptic.P384() {
		return nil, fmt.Errorf("private key must use P-384, got %s", key.Curve.Params().Name)
	}
	return key, nil
}

// exportPrivateKey writes a PEM file containing the [ecdsa.PrivateKey].
func exportPrivateKey(path string, key *ecdsa.PrivateKey) error {
	keyBytes, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	b := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyBytes,
	})
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("make parent directories: %w", err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return fmt.Errorf("write: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close: %w", err)
	}
	return nil
}

// netherNetKey returns the private key identifying the NetherNet listener, imported from path
// if it exists and generated otherwise. Generated keys are persisted to path so that the server
// identity survives restarts; an empty path yields an unsaved temporary key.
func netherNetKey(path string, log *slog.Logger) (*ecdsa.PrivateKey, error) {
	if path == "" {
		key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate key: %w", err)
		}
		log.Warn("Using a temporary private key for the NetherNet listener. Players connecting over plain HTTP may see the TOFU (Trust On First Use) prompt every time the server restarts.")
		return key, nil
	}
	key, err := importPrivateKey(path)
	if os.IsNotExist(err) {
		key, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate key: %w", err)
		}
		// Save the generated key so that players are not prompted to trust a
		// new server identity after every restart.
		if err := exportPrivateKey(path, key); err != nil {
			return nil, fmt.Errorf("export private key: %w", err)
		}
		log.Info("Generated a private key for NetherNet listener.", "path", path)
	} else if err != nil {
		return nil, fmt.Errorf("import key file: %w", err)
	}
	return key, nil
}

// netherNetListenerFunc returns a Listener accepting NetherNet connections on
// UserConfig.Network.Address. It is the transport of UserConfig.Config.
func (uc UserConfig) netherNetListenerFunc(conf Config) (Listener, error) {
	nn := uc.Network.NetherNet
	key, err := netherNetKey(nn.KeyFile, conf.Log.With("net origin", "nethernet"))
	if err != nil {
		return nil, err
	}
	r, err := parsePortRange(nn.UDPPorts)
	if err != nil {
		return nil, fmt.Errorf("parse UDP port range: %w", err)
	}
	var localIP net.IP
	if nn.LocalIP != "" {
		if localIP = net.ParseIP(nn.LocalIP); localIP == nil {
			return nil, fmt.Errorf("parse local IP: %q", nn.LocalIP)
		}
	}
	return NetherNetConfig{Address: uc.Network.Address, Key: key, Domain: nn.Domain, UDPPorts: r, LocalIP: localIP, PublicIP: nn.PublicIP}.Listener(conf)
}

// ListenNetwork returns a Listener accepting connections for conf over any
// [minecraft.Network] at address, for transports beyond the built-in NetherNet
// one, such as [minecraft.RakNet]. Use it from a Config.Listeners function.
func ListenNetwork(conf Config, network minecraft.Network, address string) (Listener, error) {
	l, err := listenerConfig(conf).ListenNetwork(network, address)
	if err != nil {
		return nil, err
	}
	return listener{Listener: l}, nil
}

// NetherNetConfig may be used to create a NetherNet Listener for a Server, accepting
// connections negotiated over a plaintext HTTP signaling endpoint. Its Listener method
// matches the Config.Listeners function signature.
//
// Clients joining by address request '/v1/join' over HTTPS before plain HTTP, on the
// server port and, for port 19132, also on 443 and 80 (see the go-nethernet endpoint
// package). So terminate HTTPS with a trusted certificate on one of those ports to avoid
// the trust prompt, and make sure every probed port answers or refuses quickly: one that
// silently drops packets delays every join.
type NetherNetConfig struct {
	// Address is the TCP address the HTTP signaling endpoint is served on. HTTPS should
	// be terminated by a reverse proxy.
	Address string
	// Key identifies the listener to players connecting over plain HTTP. If nil, a
	// temporary key is generated, causing clients using Trust On First Use (TOFU) to
	// treat every server restart as a new identity.
	Key *ecdsa.PrivateKey
	// Domain is the domain that may be shown in the trust prompt to players connecting
	// over plain HTTP. If empty, "self" is used.
	Domain string
	// HTTPServer optionally configures the server used to serve the signaling endpoint.
	// Its Handler is set by Listener; TLSConfig is ignored because the endpoint is served
	// as plaintext HTTP with HTTPS terminated by a reverse proxy. All other fields may be
	// set freely. If nil, a server with 5s/10s/30s read-header/read/idle timeouts is used.
	HTTPServer *http.Server
	// Credentials optionally supplies ICE (STUN/TURN) servers to the signaling handler.
	// It is required for servers behind NAT or a tunnel, where the reachable game path
	// cannot be established from host candidates alone; the HTTP endpoint only carries
	// signaling. If nil, no STUN/TURN servers are advertised and only host candidates
	// are gathered.
	Credentials func(ctx context.Context) (*nethernet.Credentials, error)
	// UDPPorts is the UDP port range used for player connections. See PortRange
	// for how single ports and zero bounds behave.
	UDPPorts PortRange
	// LocalIP, if set, is the only local address player connections are bound to and
	// offered on.
	LocalIP net.IP
	// PublicIP, if set, is offered to players in place of the local addresses, for
	// servers reached through a 1:1 NAT or a forwarding tunnel.
	PublicIP string
}

// parsePortRange parses "port" or "min-max" as a PortRange. An empty string
// yields the zero PortRange.
func parsePortRange(s string) (PortRange, error) {
	if s == "" {
		return PortRange{}, nil
	}
	if !strings.Contains(s, "-") {
		v, err := strconv.ParseUint(s, 10, 16)
		if err != nil {
			return PortRange{}, fmt.Errorf("parse single port: %w", err)
		}
		return PortRange{Min: uint16(v), Max: uint16(v)}, nil
	}
	parts := strings.SplitN(s, "-", 2)
	if len(parts) != 2 {
		return PortRange{}, fmt.Errorf("malformed port range: %s", s)
	}
	minimum, err := strconv.ParseUint(parts[0], 10, 16)
	if err != nil {
		return PortRange{}, fmt.Errorf("parse minimum port: %w", err)
	}
	maximum, err := strconv.ParseUint(parts[1], 10, 16)
	if err != nil {
		return PortRange{}, fmt.Errorf("parse maximum port: %w", err)
	}
	if minimum > maximum {
		return PortRange{}, fmt.Errorf("invalid port range: %d-%d", minimum, maximum)
	}
	return PortRange{Min: uint16(minimum), Max: uint16(maximum)}, nil
}

// PortRange is an inclusive UDP port range. A single port (Min == Max) is shared
// by all connections through a UDP mux; a wider range can run out of ports under
// load. Zero bounds need no validation: pion/ice's candidate gatherer leaves port
// selection to the operating system when both are zero, and substitutes 1024 for a
// zero Min.
type PortRange struct {
	Min, Max uint16
}

// closeFuncs assembles all Close() functions to be called later.
type closeFuncs []func() error

// deferClose enqueues f to be called later on Close.
func (c *closeFuncs) deferClose(f func() error) {
	*c = append(*c, f)
}

// Close calls all functions registered in c and returns
// all errors combined into one error using [errors.Join].
func (c *closeFuncs) Close() (err error) {
	for _, f := range *c {
		if f == nil {
			continue
		}
		if err2 := f(); err2 != nil {
			err = errors.Join(err, err2)
		}
	}
	return err
}

// Listener returns a Listener accepting NetherNet connections signaled over HTTP.
func (nc NetherNetConfig) Listener(conf Config) (Listener, error) {
	log := conf.Log.With("net origin", "nethernet")
	if nc.Key == nil {
		var err error
		if nc.Key, err = netherNetKey("", log); err != nil {
			return nil, err
		}
	}
	if nc.Domain == "" {
		nc.Domain = "self"
	}

	var deferred closeFuncs
	settingEngine := webrtc.SettingEngine{}
	var muxOpts []ice.UDPMuxFromPortOption
	if nc.LocalIP != nil {
		isLocalIP := func(ip net.IP) bool { return ip.Equal(nc.LocalIP) }
		settingEngine.SetIPFilter(isLocalIP)
		muxOpts = append(muxOpts, ice.UDPMuxFromPortWithIPFilter(isLocalIP))
	}
	if nc.PublicIP != "" {
		err := settingEngine.SetICEAddressRewriteRules(webrtc.ICEAddressRewriteRule{
			External:        []string{nc.PublicIP},
			AsCandidateType: webrtc.ICECandidateTypeHost,
			Mode:            webrtc.ICEAddressRewriteReplace,
		})
		if err != nil {
			return nil, fmt.Errorf("configure public IP: %w", err)
		}
	}
	if ports := nc.UDPPorts; ports.Min != 0 && ports.Min == ports.Max {
		mux, err := ice.NewMultiUDPMuxFromPort(int(ports.Min), muxOpts...)
		if err != nil {
			return nil, fmt.Errorf("allocate UDP mux: %w", err)
		}
		deferred.deferClose(mux.Close)
		settingEngine.SetICEUDPMux(mux)
	} else if err := settingEngine.SetEphemeralUDPPortRange(ports.Min, ports.Max); err != nil {
		return nil, fmt.Errorf("configure ephemeral udp port range: %w", err)
	}
	lcfg := nethernet.ListenConfig{
		API:            webrtc.NewAPI(webrtc.WithSettingEngine(settingEngine)),
		Log:            log,
		AllowAnonymous: conf.AuthDisabled,
		IssueServerIdentity: func(ctx context.Context) (*nethernet.Identity, error) {
			return nethernet.ServerIdentity(nc.Key, nc.Domain)
		},
	}

	httpLog := conf.Log.With("net origin", "nethernet-http")
	httpServer := nc.HTTPServer
	if httpServer == nil {
		httpServer = &http.Server{
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			IdleTimeout:       30 * time.Second,
		}
	}

	tcp, err := net.Listen("tcp", nc.Address)
	if err != nil {
		_ = deferred.Close()
		return nil, fmt.Errorf("listen NetherNet HTTP: %w", err)
	}
	// Once httpServer.Serve takes ownership of tcp below, closing httpServer is
	// what closes tcp: closing tcp itself as well would race Serve releasing it
	// and report a spurious net.ErrClosed on an otherwise clean shutdown.
	var serving bool
	deferred.deferClose(func() error {
		if serving {
			return httpServer.Close()
		}
		return tcp.Close()
	})

	handler := endpoint.HandlerConfig{Logger: httpLog, Credentials: nc.Credentials}.New()
	cfg := listenerConfig(conf)
	l, err := cfg.ListenNetwork(minecraft.NetherNet{
		Signaling:    handler,
		ListenConfig: lcfg,
	}, handler.NetworkID())
	if err != nil {
		_ = deferred.Close()
		return nil, fmt.Errorf("create NetherNet listener: %w", err)
	}

	httpServer.Handler = logHTTPRequests(httpLog, handler)
	serving = true
	go func() {
		err := httpServer.Serve(tcp)
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			conf.Log.Error("NetherNet HTTP listener closed unexpectedly: " + err.Error())
		}
	}()

	conf.Log.Info("NetherNet listener running.", "addr", tcp.Addr())
	return listener{Listener: l, close: deferred.Close}, nil
}

// logHTTPRequests logs signaling requests at debug level before passing them to next. The
// endpoint is publicly reachable, so anything louder would let pings and scanners spam the log.
func logHTTPRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Debug("NetherNet HTTP request.", "method", r.Method, "path", r.URL.Path, "raddr", r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// gophertunnel v1.64 does not copy the raytraced capability into the
// login packet. Only annotate the advertised packs, leaving graphics
// mode selection to the client.
type rayTracingProtocol struct {
	minecraft.Protocol
	packs map[uuid.UUID]bool
}

func (p rayTracingProtocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if info, ok := pk.(*packet.ResourcePacksInfo); ok {
		for i, pack := range info.TexturePacks {
			if p.packs[pack.UUID] {
				info.TexturePacks[i].RTXEnabled = true
			}
		}
	}
	return p.Protocol.ConvertFromLatest(pk, conn)
}

func listenerConfig(conf Config) minecraft.ListenConfig {
	cfg := minecraft.ListenConfig{
		MaximumPlayers:         conf.MaxPlayers,
		StatusProvider:         conf.StatusProvider,
		AuthenticationDisabled: conf.AuthDisabled,
		ResourcePacks:          conf.Resources,
		TexturePacksRequired:   conf.ResourcesRequired,
		Compression:            conf.Compression,
		Allow:                  conf.Allower.Allow,
	}
	rtx := make(map[uuid.UUID]bool)
	for _, pack := range conf.Resources {
		if slices.Contains(pack.Manifest().Capabilities, "raytraced") {
			rtx[pack.UUID()] = true
		}
	}
	if len(rtx) > 0 {
		cfg.AcceptedProtocols = []minecraft.Protocol{rayTracingProtocol{minecraft.DefaultProtocol, rtx}}
	}
	if conf.Log.Enabled(context.Background(), slog.LevelDebug) {
		cfg.ErrorLog = conf.Log.With("net origin", "gophertunnel")
	}
	return cfg
}

// listener is a Listener implementation that wraps around a minecraft.Listener so that it can be listened on by
// Server.
type listener struct {
	*minecraft.Listener
	close func() error // stops the sidecar HTTP signaling server, if any
}

// Accept blocks until the next connection is established and returns it. An error is returned if the Listener was
// closed using Close.
func (l listener) Accept() (session.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return conn.(session.Conn), err
}

// Disconnect disconnects a connection from the Listener with a reason.
func (l listener) Disconnect(conn session.Conn, reason string) error {
	return l.Listener.Disconnect(conn.(*minecraft.Conn), reason)
}

// Close closes the Minecraft listener and any sidecar listener it depends on.
func (l listener) Close() error {
	err := l.Listener.Close()
	if l.close != nil {
		if closeErr := l.close(); err == nil {
			err = closeErr
		}
	}
	return err
}

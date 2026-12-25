"""Pure display codec for the SkyGear proposal. No game, world or pack access."""
from itertools import product
from math import ceil
from struct import pack, unpack

N = 290
LIMIT = 1 << 24

def port(exists, mode, extract, insert):
    # SkyGear modes Both, Input, Output, Off. 0 is a valid channel.
    assert mode in range(4) and extract in range(16) and insert in range(16)
    if not exists:
        return 0
    return (34 + extract * 16 + insert, 2 + extract, 18 + insert, 1)[mode]

def read_port(x):
    assert 0 <= x < N
    if x < 2:
        return (bool(x), None, None)
    if x < 18:
        return (True, x - 2, None)
    if x < 34:
        return (True, None, x - 18)
    a, b = divmod(x - 34, 16)
    return (True, a, b)

def f32(x):
    return unpack('f', pack('f', x))[0]

def word(left, right, tier):
    # A visual-only pair. A zero port means unused, even on face 0.
    (a, x), (b, y) = left, right
    assert 0 <= a < 6 and 0 <= b < 6 and 0 <= x < N and 0 <= y < N
    assert 1 <= tier <= 3
    return x + N * (y + N * (a + 6 * (b + 6 * (tier - 1))))

def read_word(v):
    fields = []
    for base in [N, N, 6, 6]:
        v, r = divmod(v, base)
        fields.append(r)
    x, y, a, b = fields
    return (a, x), (b, y), v + 1

def groups(faces, tier):
    selected = [(i, v) for i, v in enumerate(faces) if v]
    while len(selected) % 4:
        selected.append((0, 0))
    return [(word(*selected[i:i+2], tier), word(*selected[i+2:i+4], tier))
            for i in range(0, len(selected), 4)]

def dense(faces, tier):
    # Fixed face order, one of 12 proposed identifiers carries the high bits.
    assert len(faces) == 6 and all(0 <= c < N for c in faces)
    assert 1 <= tier <= 3
    half = N**3 // 2
    def triple(a,b,c):
        return divmod(a + N*(b + N*c), half)
    high0, v = triple(*faces[:3])
    high1, m = triple(*faces[3:])
    return 4*(tier-1) + 2*high1 + high0, v, m

def restore(identifier, v, m):
    def triple(value, high):
        value += high * (N**3 // 2)
        value,a = divmod(value,N)
        c,b = divmod(value,N)
        return [a,b,c]
    return triple(v,identifier%2) + triple(m,(identifier//2)%2), identifier//4+1

def visible_groups(faces, tier):
    # Existing RP renders Off as invisible. Its server hit target is independent.
    return groups([0 if x == 1 else x for x in faces],tier)

def choose(rows, d=4):
    """Each selected column covers all kinds. Other ports cost one group per four in a row."""
    assert len(rows)==4 and all(0<=r<1<<d for r in rows)
    return min((cols.bit_count()+sum(((r & ~cols).bit_count()+3)//4 for r in rows),
                cols) for cols in range(1<<d))

def verify_cover():
    # Independent lower bound by matching for four faces, one port per distinct row and column.
    def matching(i, free):
        if i == 4:
            return 0
        best = matching(i+1, free)
        options = rows[i] & free
        while options:
            bit = options & -options
            best = max(best, 1+matching(i+1,free^bit))
            options ^= bit
        return best
    mixed = 0
    for rows in product(range(16), repeat=4):
        cost, cols = choose(rows)
        assert matching(0,15) == cost
        union = rows[0]|rows[1]|rows[2]|rows[3]
        mixed += cost < min(sum(bool(r) for r in rows), union.bit_count())
    assert choose([15,1,1,1])[0] == 2
    assert choose([63,63,63,63],6)[0] == 6
    print('PASS 65536 horizontal layouts, strictly better than either fixed grouping:',mixed)

def verify():
    verify_cover()
    assert not visible_groups([1]*6,1)
    seen = set()
    for values in product([0,1,144,145,289], repeat=6):
        for tier in [1,2,3]:
            i,v,m = dense(values,tier)
            assert 0 <= i < 12 and max(v,m) < LIMIT
            assert restore(i,v,m) == (list(values),tier)
            seen.add(i)
    assert len(seen)==12
    print('PASS dense 46875 cases, 12 identifiers, maximum',N**3//2-1)
    codes = set()
    for present, m, a, b in product(range(2), range(4), range(16), range(16)):
        x = port(present, m, a, b)
        assert read_port(x) == (bool(present), a if present and m in (0,1) else None,
                                b if present and m in (0,2) else None)
        codes.add(x)
    assert codes == set(range(N))
    # Exhaust all low and high digits separately, including boundary carries.
    for a, b, tier in product(range(6), range(6), range(1,4)):
        for x, y in product([0, 1, 17, 18, 33, 34, 288, 289], repeat=2):
            v = word((a,x), (b,y), tier)
            assert f32(v) == v and read_word(v) == ((a,x), (b,y), tier)
    for x, y in product(range(N), repeat=2):
        v = word((5,x), (4,y), 3)
        assert read_word(v) == ((5,x), (4,y), 3)
    for mask, tier in product(range(64), range(1,4)):
        faces = [port(mask & (1<<i), i%4, i, 15-i) for i in range(6)]
        pairs = groups(faces,tier)
        assert len(pairs) == ceil(mask.bit_count()/4)
        out = [0]*6
        for pair in pairs:
            for value in pair:
                a,b,t = read_word(value)
                assert tier == t
                for side,code in [a,b]:
                    if code:
                        assert not out[side]
                        out[side] = code
        assert out == faces
    maximum = word((5,289), (5,289), 3)
    assert maximum == 9082799 and maximum < LIMIT
    print('PASS port codes, packed pairs, 64 masks x 3 tiers, maximum', maximum)

if __name__ == '__main__':
    verify()
    for d, net in [(4,3),(6,3),(6,1)]:
        k, l = 1+3*2**d, 1+net*2**d
        print('faces',d,'network tiers',net,'raw incl empty',k**3*l,
              'pair registrations', k*k + k*l, 'single-port states', d*3*(N-1))

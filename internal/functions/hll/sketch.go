package hll

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"slices"
	"sort"
	"time"

	"github.com/goccy/googlesqlite/internal/value"
)

// DefaultPrecision is the precision of HLL_COUNT.INIT without one, and of
// APPROX_COUNT_DISTINCT.
const DefaultPrecision = 15

const (
	minPrecision = 10
	maxPrecision = 24
	// A sparse value is an index of this many bits more than the precision.
	sparseExtra        = 5
	maxSparsePrecision = 25
	rhoBits            = 6
)

// The value types of a sketch (zetasketch's proto/custom-value-type.proto and
// unique-stats.proto).
const (
	typeInt64      = 8
	typeString     = 11
	typeNumeric    = 188553293
	typeBigNumeric = 188553294
)

// Sketch is a HyperLogLog++ sketch as ZetaSketch keeps and serializes it.
// Few values stay in the sparse form, a set of indexes of sparsePrecision
// bits; more of them go to the normal form, one register for each index of
// precision bits.
type Sketch struct {
	numValues       int64
	valueType       uint64
	precision       int
	sparsePrecision int
	sparse          map[uint32]struct{}
	registers       []byte
}

// NewSketch returns an empty sketch.
func NewSketch(precision int64) (*Sketch, error) {
	if precision < minPrecision || precision > maxPrecision {
		return nil, fmt.Errorf("HLL_COUNT: the precision must be from %d to %d but is %d", minPrecision, maxPrecision, precision)
	}
	return &Sketch{
		precision:       int(precision),
		sparsePrecision: min(int(precision)+sparseExtra, maxSparsePrecision),
		sparse:          map[uint32]struct{}{},
	}, nil
}

// Add counts a value. It reports whether the sketch can hold the value's type:
// HLL_COUNT.INIT takes fewer types than APPROX_COUNT_DISTINCT.
func (s *Sketch) Add(v value.Value) bool {
	var b []byte
	switch v := v.(type) {
	case value.IntValue:
		b = binary.LittleEndian.AppendUint64(nil, uint64(v))
		s.valueType = typeInt64
	case value.StringValue:
		b = []byte(v)
		s.valueType = typeString
	case value.BytesValue:
		b = []byte(v)
		s.valueType = typeString
	case *value.NumericValue:
		s.valueType = typeNumeric
		b = make([]byte, 16)
		scale := int64(9)
		if v.IsBigNumeric {
			s.valueType = typeBigNumeric
			b = make([]byte, 32)
			scale = 38
		}
		fillScaled(b, v.Rat, scale)
	case value.FloatValue:
		b = binary.LittleEndian.AppendUint64(nil, math.Float64bits(float64(v)+0))
	case value.DateValue:
		days := time.Time(v).Unix() / (24 * 60 * 60)
		b = binary.LittleEndian.AppendUint32(nil, uint32(int32(days)))
	case value.TimestampValue:
		b = binary.LittleEndian.AppendUint64(nil, uint64(time.Time(v).UnixMicro()))
	default:
		return false
	}
	s.numValues++
	hash := fingerprint2011(b)
	if s.registers != nil {
		s.setRegister(uint32(hash>>(64-s.precision)), rho(hash, 64-s.precision))
		return true
	}
	s.sparse[s.encodeSparse(uint32(hash>>(64-s.sparsePrecision)), rho(hash, 64-s.sparsePrecision))] = struct{}{}
	s.normalizeIfLarge()
	return true
}

// fillScaled writes the little-endian two's complement of a number with a
// fixed number of decimal places.
func fillScaled(b []byte, r *big.Rat, scale int64) {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(scale), nil)
	n := new(big.Int).Mul(r.Num(), factor)
	n.Quo(n, r.Denom())
	if n.Sign() < 0 {
		n.Add(n, new(big.Int).Lsh(big.NewInt(1), uint(8*len(b))))
	}
	n.FillBytes(b)
	slices.Reverse(b)
}

// rho is one more than the number of leading zeros of the last n bits of v.
func rho(v uint64, n int) byte {
	w := v << (64 - n)
	if w == 0 {
		return byte(n + 1)
	}
	return byte(bits.LeadingZeros64(w) + 1)
}

// rhoFlag marks a sparse value that spells its rho out.
func (s *Sketch) rhoFlag() uint32 {
	return 1 << max(s.sparsePrecision, s.precision+rhoBits)
}

func (s *Sketch) encodeSparse(index uint32, sparseRho byte) uint32 {
	extra := s.sparsePrecision - s.precision
	if index&(1<<extra-1) != 0 {
		return index
	}
	return s.rhoFlag() | index>>extra<<rhoBits | uint32(sparseRho)
}

// decodeSparse returns the sparse index of a value, and its rho if the value
// spells it out.
func (s *Sketch) decodeSparse(v uint32) (index uint32, sparseRho byte) {
	if v&s.rhoFlag() == 0 {
		return v, 0
	}
	return (v ^ s.rhoFlag()) >> rhoBits << (s.sparsePrecision - s.precision), byte(v & (1<<rhoBits - 1))
}

func (s *Sketch) setRegister(index uint32, r byte) {
	s.registers[index] = max(s.registers[index], r)
}

// sortedSparse returns the sparse values in order, each index once.
func (s *Sketch) sortedSparse() []uint32 {
	values := make([]uint32, 0, len(s.sparse))
	for v := range s.sparse {
		values = append(values, v)
	}
	slices.Sort(values)
	unique := values[:0]
	for i, v := range values {
		if i+1 < len(values) && v&s.rhoFlag() != 0 {
			index, _ := s.decodeSparse(v)
			if next, _ := s.decodeSparse(values[i+1]); next == index {
				continue
			}
		}
		unique = append(unique, v)
	}
	return unique
}

func sparseBytes(values []uint32) []byte {
	var b []byte
	last := uint32(0)
	for _, v := range values {
		b = binary.AppendUvarint(b, uint64(v-last))
		last = v
	}
	return b
}

// normalizeIfLarge leaves the sparse form once there are more values than it
// has bytes.
func (s *Sketch) normalizeIfLarge() {
	if s.registers == nil && len(s.sparse) >= s.maxSparseBytes() {
		s.normalize()
	}
}

func (s *Sketch) maxSparseBytes() int { return 1 << s.precision * 3 / 4 }

func (s *Sketch) normalize() {
	s.registers = make([]byte, 1<<s.precision)
	extra := s.sparsePrecision - s.precision
	for v := range s.sparse {
		index, r := s.decodeSparse(v)
		if v&s.rhoFlag() == 0 {
			r = rho(uint64(index), extra)
		} else {
			r += byte(extra)
		}
		s.setRegister(index>>extra, r)
	}
	s.sparse = nil
}

// downgradeRho returns the rho of an index once its last bits count too.
func downgradeRho(index uint32, r byte, from, to int) byte {
	if from == to {
		return r
	}
	if suffix := index << (32 - from + to); suffix != 0 {
		return byte(bits.LeadingZeros32(suffix) + 1)
	}
	return r + byte(from-to)
}

// downgrade lowers the precision of a sketch.
func (s *Sketch) downgrade(precision, sparsePrecision int) {
	if s.precision <= precision && s.sparsePrecision <= sparsePrecision {
		return
	}
	old := *s
	s.precision = min(s.precision, precision)
	s.sparsePrecision = min(s.sparsePrecision, sparsePrecision)
	if old.registers != nil {
		s.registers = make([]byte, 1<<s.precision)
		for i, r := range old.registers {
			if r != 0 {
				index := uint32(i)
				s.setRegister(index>>(old.precision-s.precision), downgradeRho(index, r, old.precision, s.precision))
			}
		}
		return
	}
	s.sparse = make(map[uint32]struct{}, len(old.sparse))
	for v := range old.sparse {
		index, r := old.decodeSparse(v)
		r = downgradeRho(index, r, old.sparsePrecision, s.sparsePrecision)
		s.sparse[s.encodeSparse(index>>(old.sparsePrecision-s.sparsePrecision), r)] = struct{}{}
	}
	s.normalizeIfLarge()
}

// Merge adds the values of another sketch, which it may change.
func (s *Sketch) Merge(other *Sketch) error {
	if s.valueType != other.valueType && s.valueType != 0 && other.valueType != 0 {
		return fmt.Errorf("HLL_COUNT: the sketches are of different types")
	}
	s.downgrade(other.precision, other.sparsePrecision)
	other.downgrade(s.precision, s.sparsePrecision)
	s.valueType = max(s.valueType, other.valueType)
	s.numValues += other.numValues
	if s.registers == nil && other.registers == nil {
		for v := range other.sparse {
			s.sparse[v] = struct{}{}
		}
		s.normalizeIfLarge()
		return nil
	}
	if s.registers == nil {
		s.normalize()
	}
	if other.registers == nil {
		other.normalize()
	}
	for i, r := range other.registers {
		s.registers[i] = max(s.registers[i], r)
	}
	return nil
}

// compact returns the sparse values, or nil once the sketch is normal.
func (s *Sketch) compact() []uint32 {
	if s.registers != nil {
		return nil
	}
	values := s.sortedSparse()
	if len(sparseBytes(values)) >= s.maxSparseBytes() {
		s.normalize()
		return nil
	}
	return values
}

// Estimate returns the number of different values.
func (s *Sketch) Estimate() int64 {
	values := s.compact()
	if s.registers == nil {
		buckets := float64(int(1) << s.sparsePrecision)
		return int64(math.Floor(buckets*math.Log(buckets/(buckets-float64(len(values)))) + 0.5))
	}
	zeros, sum := 0, 0.0
	for _, r := range s.registers {
		if r == 0 {
			zeros++
		}
		sum += 1 / float64(uint64(1)<<r)
	}
	m := float64(int(1) << s.precision)
	if zeros > 0 {
		if h := m * math.Log(m/float64(zeros)); h <= float64(linearCountingThreshold(s.precision)) {
			return int64(math.Floor(h + 0.5))
		}
	}
	estimate := 0.7213 / (1 + 1.079/m) * m * m / sum
	return int64(math.Floor(estimate - estimateBias(estimate, s.precision) + 0.5))
}

// Where linear counting is the better estimate, by precision from 4 to 18.
var linearCountingThresholds = [...]int{
	10, 20, 40, 80, 220, 400, 900, 1800, 3100, 6500, 11500, 20000, 50000, 120000, 350000,
}

func linearCountingThreshold(precision int) int {
	if i := precision - 4; i < len(linearCountingThresholds) {
		return linearCountingThresholds[i]
	}
	return 5 * (1 << precision) / 2
}

// estimateBias returns the mean error of a raw estimate, from the six nearest
// estimates whose error is known.
func estimateBias(estimate float64, precision int) float64 {
	const neighbors = 6
	i := precision - 4
	if i >= len(biasMeans) {
		return 0
	}
	means, values := biasMeans[i], biasValues[i]
	if estimate < means[0] || estimate > means[len(means)-1] {
		return 0
	}
	at := sort.SearchFloat64s(means, estimate)
	type weighted struct{ bias, distance float64 }
	var nearest []weighted
	for j := max(0, at-neighbors); j < min(len(means), at+neighbors); j++ {
		nearest = append(nearest, weighted{values[j], (means[j] - estimate) * (means[j] - estimate)})
	}
	slices.SortStableFunc(nearest, func(a, b weighted) int {
		switch {
		case a.distance < b.distance:
			return -1
		case a.distance > b.distance:
			return 1
		}
		return 0
	})
	nearest = nearest[:min(neighbors, len(nearest))]
	if nearest[0].distance == 0 {
		return nearest[0].bias
	}
	sum, weight := 0.0, 0.0
	for _, n := range nearest {
		weight += 1 / n.distance
		sum += n.bias / n.distance
	}
	return sum / weight
}

// The fields of zetasketch's AggregatorStateProto and of its
// HyperLogLogPlusUniqueStateProto, as tags.
const (
	tagType            = 1 << 3
	tagNumValues       = 2 << 3
	tagEncodingVersion = 3 << 3
	tagValueType       = 4 << 3
	tagState           = 112<<3 | 2
	tagSparseSize      = 2 << 3
	tagPrecision       = 3 << 3
	tagSparsePrecision = 4 << 3
	tagData            = 5<<3 | 2
	tagSparseData      = 6<<3 | 2

	hllPlusUnique   = 112
	encodingVersion = 2
)

// Bytes serializes the sketch.
func (s *Sketch) Bytes() []byte {
	field := func(b []byte, tag, v uint64) []byte {
		return binary.AppendUvarint(binary.AppendUvarint(b, tag), v)
	}
	values := s.compact()
	var state []byte
	if len(values) > 0 {
		state = field(state, tagSparseSize, uint64(len(values)))
	}
	state = field(state, tagPrecision, uint64(s.precision))
	state = field(state, tagSparsePrecision, uint64(s.sparsePrecision))
	if s.registers != nil {
		state = append(field(state, tagData, uint64(len(s.registers))), s.registers...)
	} else {
		data := sparseBytes(values)
		state = append(field(state, tagSparseData, uint64(len(data))), data...)
	}
	b := field(nil, tagType, hllPlusUnique)
	b = field(b, tagNumValues, uint64(s.numValues))
	b = field(b, tagEncodingVersion, encodingVersion)
	if s.valueType != 0 {
		b = field(b, tagValueType, s.valueType)
	}
	return append(field(b, tagState, uint64(len(state))), state...)
}

// ParseSketch reads a serialized sketch.
func ParseSketch(b []byte) (*Sketch, error) {
	s := &Sketch{}
	var state []byte
	isSketch := false
	err := eachField(b, func(tag, v uint64, data []byte) {
		switch tag {
		case tagType:
			isSketch = v == hllPlusUnique
		case tagNumValues:
			s.numValues = int64(v)
		case tagValueType:
			s.valueType = v
		case tagState:
			state = data
		}
	})
	if err != nil {
		return nil, err
	}
	var sparse []byte
	err = eachField(state, func(tag, v uint64, data []byte) {
		switch tag {
		case tagPrecision:
			s.precision = int(v)
		case tagSparsePrecision:
			s.sparsePrecision = int(v)
		case tagData:
			s.registers = slices.Clone(data)
		case tagSparseData:
			sparse = data
		}
	})
	if err != nil {
		return nil, err
	}
	if !isSketch || s.precision < minPrecision || s.precision > maxPrecision ||
		s.sparsePrecision < s.precision || s.sparsePrecision > maxSparsePrecision ||
		(s.registers != nil && len(s.registers) != 1<<s.precision) {
		return nil, errInvalidSketch
	}
	if s.registers != nil {
		return s, nil
	}
	s.sparse = map[uint32]struct{}{}
	last := uint32(0)
	for len(sparse) > 0 {
		v, n := binary.Uvarint(sparse)
		if n <= 0 {
			return nil, errInvalidSketch
		}
		sparse = sparse[n:]
		last += uint32(v)
		s.sparse[last] = struct{}{}
	}
	return s, nil
}

var errInvalidSketch = fmt.Errorf("HLL_COUNT: invalid HLL++ sketch")

// eachField reads the fields of a protocol buffer.
func eachField(b []byte, field func(tag, v uint64, data []byte)) error {
	for len(b) > 0 {
		tag, n := binary.Uvarint(b)
		if n <= 0 {
			return errInvalidSketch
		}
		b = b[n:]
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return errInvalidSketch
		}
		b = b[n:]
		switch tag & 7 {
		case 0:
			field(tag, v, nil)
		case 2:
			if v > uint64(len(b)) {
				return errInvalidSketch
			}
			field(tag, 0, b[:v])
			b = b[v:]
		default:
			return errInvalidSketch
		}
	}
	return nil
}

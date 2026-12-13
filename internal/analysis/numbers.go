package analysis

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// NumberSet is used for sparse selection in CLI and viewer queries.
type NumberSet struct {
	members map[uint64]struct{}
}

func (s *NumberSet) Sorted() []uint64 {
	return slices.Sorted(maps.Keys(s.members))
}

func (s *NumberSet) Has(n uint64) bool {
	if s == nil {
		return false
	}
	_, ok := s.members[n]
	return ok
}

// ParseNumbers limits entries before allocating the set. Packet IDs may use
// hexadecimal and include zero. Event sequences are positive decimal values.
func ParseNumbers(value string, packetIDs bool) (*NumberSet, error) {
	if strings.Count(value, ",") >= 512 {
		return nil, errors.New("at most 512 entries are allowed")
	}
	result := &NumberSet{members: make(map[uint64]struct{})}
	for term := range strings.SplitSeq(value, ",") {
		base, bits := 10, 64
		if packetIDs {
			bits = 32
			if strings.HasPrefix(term, "0x") {
				base = 16
				term = term[2:]
			}
		}
		n, err := strconv.ParseUint(term, base, bits)
		if err != nil || !packetIDs && n == 0 {
			return nil, errors.New("invalid number in selection")
		}
		result.members[n] = struct{}{}
	}
	return result, nil
}

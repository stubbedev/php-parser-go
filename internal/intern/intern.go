package intern

import (
	"bytes"
	"hash/maphash"
)

type Set struct {
	seed maphash.Seed
	at   map[uint64]uint32
}

func New() Set { return Set{seed: maphash.MakeSeed(), at: map[uint64]uint32{}} }

func (s *Set) Reset() { clear(s.at) }

func (s *Set) Dedupe(text []byte, start int) ([]byte, uint32) {
	added := text[start:]
	hash := maphash.Bytes(s.seed, added)
	at, ok := s.at[hash]
	if ok && int(at)+len(added) <= start && bytes.Equal(text[at:int(at)+len(added)], added) {
		return text[:start], at
	}
	if !ok {
		s.at[hash] = uint32(start)
	}
	return text, uint32(start)
}

func (s *Set) Keep(text []byte, start int) {
	hash := maphash.Bytes(s.seed, text[start:])
	if _, ok := s.at[hash]; !ok {
		s.at[hash] = uint32(start)
	}
}

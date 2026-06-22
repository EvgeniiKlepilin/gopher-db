package gopherdb

import (
	"encoding/binary"
	"io"
)

type Entry struct {
	key []byte
	val []byte
}

func (ent *Entry) Encode() []byte {
	data := make([]byte, 4+4+len(ent.key)+len(ent.val))
	binary.LittleEndian.PutUint32(data[0:4], uint32(len(ent.key)))
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(ent.val)))
	copy(data[8:], ent.key)
	copy(data[8+len(ent.key):], ent.val)
	return data
}

func (ent *Entry) Decode(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	key_size := binary.LittleEndian.Uint32(data[0:4])
	val_size := binary.LittleEndian.Uint32(data[4:8])
	ent.key = data[8 : 8+key_size]
	ent.val = data[8+key_size : 8+key_size+val_size]
	return nil
}

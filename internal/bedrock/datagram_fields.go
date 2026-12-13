package bedrock

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

func (f *WireFields) traceUDP(raw []byte) { f.walkUDP(raw, nil) }

func (f *WireFields) walkUDP(raw []byte, visit func(wireFrame)) {
	pos := 0
	take := func(path string, n int, codec string) uint32 {
		if f.Issue != "" || f.Limited {
			return 0
		}
		if n < 1 || n > len(raw)-pos {
			f.Issue = fmt.Sprintf("invalid or short %s at byte %d", path, pos)
			return 0
		}
		b := raw[pos : pos+n]
		var num uint32
		switch codec {
		case "u8":
			num = uint32(b[0])
		case "be16":
			num = uint32(binary.BigEndian.Uint16(b))
		case "le24":
			num = uint24LE(b)
		case "be32":
			num = binary.BigEndian.Uint32(b)
		}
		value := strconv.FormatUint(uint64(num), 10)
		if codec == "bytes" {
			value = fmt.Sprintf("%d bytes", n)
		}
		f.add(path, codec, pos, n, value)
		pos += n
		return num
	}
	if len(raw) == 0 {
		f.Issue = "empty datagram"
		return
	}
	if raw[0]&0x80 == 0 {
		take("/MessageID", 1, "u8")
		return
	}
	flags := take("/Flags", 1, "u8")
	if flags&0x60 == 0x60 {
		f.Issue = "conflicting acknowledgement flags"
		return
	}
	if flags&0x60 != 0 {
		count := take("/RecordCount", 2, "be16")
		for i := uint32(0); i < count && f.Issue == "" && !f.Limited; i++ {
			path := fmt.Sprintf("/Records/%d/", i)
			single := take(path+"Single", 1, "u8")
			if single > 1 {
				f.Issue = "unknown acknowledgement record"
				return
			}
			first := take(path+"First", 3, "le24")
			if single == 0 {
				last := take(path+"Last", 3, "le24")
				if f.Issue == "" && last < first {
					f.Issue = "reversed range"
				}
			}
		}
		if pos != len(raw) && f.Issue == "" && !f.Limited {
			f.Issue = "trailing acknowledgement bytes"
		}
		return
	}
	sequence := take("/Sequence", 3, "le24")
	for i := 0; pos < len(raw) && f.Issue == "" && !f.Limited; i++ {
		path := fmt.Sprintf("/Frames/%d/", i)
		header := take(path+"Flags", 1, "u8")
		bits := take(path+"BitLength", 2, "be16")
		if f.Issue != "" || f.Limited {
			return
		}
		if bits == 0 || bits%8 != 0 {
			f.Issue = "zero or non-byte frame length"
			return
		}
		mode := header >> 5
		if mode > 4 {
			f.Issue = "unsupported reliability"
			return
		}
		frame := wireFrame{Datagram: sequence, Mode: mode, Split: header&0x10 != 0}
		if mode >= 2 {
			frame.MessageIndex = take(path+"MessageIndex", 3, "le24")
		}
		if mode == 1 || mode == 4 {
			take(path+"SequenceIndex", 3, "le24")
		}
		if mode == 1 || mode == 3 || mode == 4 {
			frame.OrderIndex = take(path+"OrderIndex", 3, "le24")
			frame.OrderChannel = take(path+"OrderChannel", 1, "u8")
		}
		if frame.Split {
			frame.Count = take(path+"SplitCount", 4, "be32")
			frame.SplitID = take(path+"SplitID", 2, "be16")
			frame.Index = take(path+"SplitIndex", 4, "be32")
			if f.Issue == "" && !f.Limited && frame.Index >= frame.Count {
				f.Issue = "invalid split index"
				return
			}
		}
		frame.Offset, frame.Bytes = pos, int(bits/8)
		take(path+"Payload", frame.Bytes, "bytes")
		if visit != nil && f.Issue == "" && !f.Limited {
			visit(frame)
		}
	}
}

package congestion

import "github.com/pion/rtcp"

// TWCC vectors pad to 16 bits; symbols beyond PacketStatusCount are not loss.
func trimTWCCPadding(feedback *rtcp.TransportLayerCC) *rtcp.TransportLayerCC {
	result := *feedback
	result.PacketChunks = make([]rtcp.PacketStatusChunk, 0, len(feedback.PacketChunks))
	remaining := int(feedback.PacketStatusCount)
	for _, chunk := range feedback.PacketChunks {
		if remaining == 0 {
			break
		}
		switch chunk := chunk.(type) {
		case *rtcp.StatusVectorChunk:
			view := *chunk
			length := min(remaining, len(chunk.SymbolList))
			view.SymbolList = chunk.SymbolList[:length]
			result.PacketChunks = append(result.PacketChunks, &view)
			remaining -= length
		case *rtcp.RunLengthChunk:
			view := *chunk
			length := min(remaining, int(chunk.RunLength))
			view.RunLength = uint16(length)
			result.PacketChunks = append(result.PacketChunks, &view)
			remaining -= length
		default:
			result.PacketChunks = append(result.PacketChunks, chunk)
		}
	}
	return &result
}

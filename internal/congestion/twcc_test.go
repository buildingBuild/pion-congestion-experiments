package congestion

import (
	"testing"

	"github.com/pion/rtcp"
)

func TestTWCCPaddingDoesNotBecomeLoss(t *testing.T) {
	vector := &rtcp.StatusVectorChunk{
		Type: rtcp.TypeTCCStatusVectorChunk, SymbolSize: rtcp.TypeTCCSymbolSizeOneBit,
		SymbolList: []uint16{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	report := &rtcp.TransportLayerCC{PacketStatusCount: 3, PacketChunks: []rtcp.PacketStatusChunk{vector}}
	view := trimTWCCPadding(report)
	got := view.PacketChunks[0].(*rtcp.StatusVectorChunk).SymbolList
	if len(got) != 3 || got[0] != 1 || got[1] != 0 || got[2] != 1 {
		t.Fatalf("real statuses were not preserved: %v", got)
	}
	if len(vector.SymbolList) != 14 || report.PacketStatusCount != 3 {
		t.Fatal("normalization modified the original wire report")
	}
}

func TestTWCCPaddingAcrossChunks(t *testing.T) {
	run := &rtcp.RunLengthChunk{RunLength: 5, PacketStatusSymbol: 1}
	report := &rtcp.TransportLayerCC{PacketStatusCount: 9, PacketChunks: []rtcp.PacketStatusChunk{
		&rtcp.StatusVectorChunk{SymbolList: []uint16{1, 1, 0, 1, 1, 1, 1}}, run,
		&rtcp.RunLengthChunk{RunLength: 10},
	}}
	view := trimTWCCPadding(report)
	if len(view.PacketChunks) != 2 || view.PacketChunks[1].(*rtcp.RunLengthChunk).RunLength != 2 || run.RunLength != 5 {
		t.Fatalf("did not stop at PacketStatusCount: %+v", view.PacketChunks)
	}
}

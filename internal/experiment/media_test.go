package experiment

import (
	"io"
	"testing"
	"time"
)

func TestVideoSendLoop(t *testing.T) {
	config := DefaultConfig()
	config.Controller.Mode = "fixed"
	testSession := openTestVideo(t, config, nil)
	session := &mediaSession{
		peers: testSession.peers, track: testSession.track,
		controller: testSession.controller, sampler: testSession.sampler, output: io.Discard,
	}
	result, err := session.send(mediaConfig{
		kind: "video", duration: time.Second, sampleInterval: time.Second / 30,
		payloadBytes: config.Video.InitialPayloadBytes, videoOptions: &config,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.samples == 0 || result.samples > 30 {
		t.Fatalf("unexpected sample count for a one-second run: %d", result.samples)
	}
	wantBytes := videoPayloadBytes(config.Controller.InitialBitrate, time.Second/30)
	if result.finalSampleBytes != wantBytes || result.payloadBytes != uint64(result.samples*wantBytes) {
		t.Fatalf("source did not use the controller's target: %+v", result)
	}
	if err := session.track.waitForPacket("video"); err != nil {
		t.Fatal(err)
	}
}

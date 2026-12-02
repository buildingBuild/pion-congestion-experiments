package experiment

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/pion/webrtc/v4"
)

func runText(message string, output io.Writer) error {
	fmt.Fprintln(output, "\n=== Text transfer: Peer A -> Peer B ===")

	if strings.TrimSpace(message) == "" {
		message = defaultMessage
	}

	peers, err := newPeerPair(output)
	if err != nil {
		return err
	}
	defer peers.close()

	channelOpened := make(chan struct{}, 1)
	replyReceived := make(chan string, 1)
	peerBChannelReady := make(chan *webrtc.DataChannel, 1)
	callbackErrors := make(chan error, 1)

	peers.receiver.OnDataChannel(func(peerBDataChannel *webrtc.DataChannel) {
		fmt.Fprintln(output, "Peer B received data channel:", peerBDataChannel.Label())
		peerBChannelReady <- peerBDataChannel

		peerBDataChannel.OnMessage(func(received webrtc.DataChannelMessage) {
			fmt.Fprintln(output, "Peer B received:", string(received.Data))

			reply := fmt.Sprintf("ACK from Peer B: received %d bytes", len(received.Data))
			if err := peerBDataChannel.SendText(reply); err != nil {
				select {
				case callbackErrors <- fmt.Errorf("Peer B send acknowledgement: %w", err):
				default:
				}
			}
		})
	})

	peerADataChannel, err := peers.sender.CreateDataChannel("Syntra text experiment", nil)
	if err != nil {
		return fmt.Errorf("Peer A create data channel: %w", err)
	}

	peerADataChannel.OnOpen(func() {
		fmt.Fprintln(output, "Peer A data channel opened")
		channelOpened <- struct{}{}
	})
	peerADataChannel.OnMessage(func(received webrtc.DataChannelMessage) {
		replyReceived <- string(received.Data)
	})

	if err := peers.negotiate(); err != nil {
		return err
	}

	if err := waitForDataChannel(channelOpened, callbackErrors); err != nil {
		return err
	}

	startedAt := time.Now()
	if err := peerADataChannel.SendText(message); err != nil {
		return fmt.Errorf("Peer A send text: %w", err)
	}

	var reply string
	select {
	case reply = <-replyReceived:
	case err := <-callbackErrors:
		return err
	case <-time.After(connectionTimeout):
		return fmt.Errorf("Peer A timed out waiting for Peer B's acknowledgement")
	}
	roundTripTime := time.Since(startedAt)
	fmt.Fprintln(output, "Peer A received:", reply)

	var peerBDataChannel *webrtc.DataChannel
	select {
	case peerBDataChannel = <-peerBChannelReady:
	case <-time.After(connectionTimeout):
		return fmt.Errorf("Peer B data channel was not available")
	}

	printTextMetrics(output, peers, peerADataChannel, peerBDataChannel, roundTripTime)
	return nil
}

func waitForDataChannel(opened <-chan struct{}, callbackErrors <-chan error) error {
	select {
	case <-opened:
		return nil
	case err := <-callbackErrors:
		return err
	case <-time.After(connectionTimeout):
		return fmt.Errorf("data channel timed out while opening")
	}
}

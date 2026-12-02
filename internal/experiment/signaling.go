package experiment

import (
	"fmt"
	"time"

	"github.com/pion/webrtc/v4"
)

func (peers *peerPair) negotiate() error {
	offer, err := peers.sender.CreateOffer(nil)
	if err != nil {
		return fmt.Errorf("Peer A create offer: %w", err)
	}

	offerGatheringComplete := webrtc.GatheringCompletePromise(peers.sender)
	if err := peers.sender.SetLocalDescription(offer); err != nil {
		return fmt.Errorf("Peer A set local description: %w", err)
	}
	if err := waitForICEGathering("Peer A", offerGatheringComplete); err != nil {
		return err
	}

	if err := peers.receiver.SetRemoteDescription(*peers.sender.LocalDescription()); err != nil {
		return fmt.Errorf("Peer B accept offer: %w", err)
	}

	answer, err := peers.receiver.CreateAnswer(nil)
	if err != nil {
		return fmt.Errorf("Peer B create answer: %w", err)
	}

	answerGatheringComplete := webrtc.GatheringCompletePromise(peers.receiver)
	if err := peers.receiver.SetLocalDescription(answer); err != nil {
		return fmt.Errorf("Peer B set local description: %w", err)
	}
	if err := waitForICEGathering("Peer B", answerGatheringComplete); err != nil {
		return err
	}

	if err := peers.sender.SetRemoteDescription(*peers.receiver.LocalDescription()); err != nil {
		return fmt.Errorf("Peer A accept answer: %w", err)
	}

	return nil
}

func waitForICEGathering(name string, complete <-chan struct{}) error {
	select {
	case <-complete:
		return nil
	case <-time.After(connectionTimeout):
		return fmt.Errorf("%s ICE gathering timed out", name)
	}
}

func (peers *peerPair) waitUntilConnected() error {
	timer := time.NewTimer(connectionTimeout)
	defer timer.Stop()

	for {
		select {
		case state := <-peers.senderStates:
			switch state {
			case webrtc.PeerConnectionStateConnected:
				return nil
			case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
				return fmt.Errorf("Peer A connection became %s", state)
			}
		case <-timer.C:
			return fmt.Errorf("peer connection timed out")
		}
	}
}

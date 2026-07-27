package main

import (
	"fmt"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
)

const connectionTimeout = 10 * time.Second

type peerPair struct {
	peerA             *webrtc.PeerConnection
	peerB             *webrtc.PeerConnection
	peerAStateUpdates chan webrtc.PeerConnectionState
}

func newPeerPair() (*peerPair, error) {
	settingEngine := webrtc.SettingEngine{}
	settingEngine.SetIncludeLoopbackCandidate(true)
	settingEngine.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settingEngine))

	peerA, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, fmt.Errorf("create Peer A: %w", err)
	}

	peerB, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		_ = peerA.Close()
		return nil, fmt.Errorf("create Peer B: %w", err)
	}

	fmt.Println("Peer A created")
	fmt.Println("Peer B created")

	stateUpdates := make(chan webrtc.PeerConnectionState, 8)
	watchPeerState("Peer A", peerA, stateUpdates)
	watchPeerState("Peer B", peerB, nil)

	return &peerPair{
		peerA:             peerA,
		peerB:             peerB,
		peerAStateUpdates: stateUpdates,
	}, nil
}

func (peers *peerPair) close() {
	_ = peers.peerA.Close()
	_ = peers.peerB.Close()
}

func watchPeerState(
	name string,
	peer *webrtc.PeerConnection,
	updates chan<- webrtc.PeerConnectionState,
) {
	peer.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		fmt.Printf("%s state: %s\n", name, state)

		if updates != nil {
			select {
			case updates <- state:
			default:
			}
		}
	})
}

func (peers *peerPair) negotiate() error {
	offer, err := peers.peerA.CreateOffer(nil)
	if err != nil {
		return fmt.Errorf("Peer A create offer: %w", err)
	}

	offerGatheringComplete := webrtc.GatheringCompletePromise(peers.peerA)
	if err := peers.peerA.SetLocalDescription(offer); err != nil {
		return fmt.Errorf("Peer A set local description: %w", err)
	}
	if err := waitForICEGathering("Peer A", offerGatheringComplete); err != nil {
		return err
	}

	if err := peers.peerB.SetRemoteDescription(*peers.peerA.LocalDescription()); err != nil {
		return fmt.Errorf("Peer B accept offer: %w", err)
	}

	answer, err := peers.peerB.CreateAnswer(nil)
	if err != nil {
		return fmt.Errorf("Peer B create answer: %w", err)
	}

	answerGatheringComplete := webrtc.GatheringCompletePromise(peers.peerB)
	if err := peers.peerB.SetLocalDescription(answer); err != nil {
		return fmt.Errorf("Peer B set local description: %w", err)
	}
	if err := waitForICEGathering("Peer B", answerGatheringComplete); err != nil {
		return err
	}

	if err := peers.peerA.SetRemoteDescription(*peers.peerB.LocalDescription()); err != nil {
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
		case state := <-peers.peerAStateUpdates:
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

package experiment

import (
	"fmt"
	"io"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
)

const connectionTimeout = 10 * time.Second

type peerPair struct {
	sender       *webrtc.PeerConnection
	receiver     *webrtc.PeerConnection
	senderStates chan webrtc.PeerConnectionState
}

func newPeerPair(output io.Writer) (*peerPair, error) {
	api := webrtc.NewAPI(webrtc.WithSettingEngine(localSettingEngine()))
	return createPeerPair(api, api, output)
}

func localSettingEngine() webrtc.SettingEngine {
	settingEngine := webrtc.SettingEngine{}
	settingEngine.SetIncludeLoopbackCandidate(true)
	settingEngine.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	return settingEngine
}

func createPeerPair(senderAPI, receiverAPI *webrtc.API, output io.Writer) (*peerPair, error) {
	sender, err := senderAPI.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, fmt.Errorf("create Peer A: %w", err)
	}

	receiver, err := receiverAPI.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		_ = sender.Close()
		return nil, fmt.Errorf("create Peer B: %w", err)
	}

	fmt.Fprintln(output, "Peer A created")
	fmt.Fprintln(output, "Peer B created")

	stateUpdates := make(chan webrtc.PeerConnectionState, 8)
	watchPeerState("Peer A", sender, stateUpdates, output)
	watchPeerState("Peer B", receiver, nil, output)

	return &peerPair{
		sender:       sender,
		receiver:     receiver,
		senderStates: stateUpdates,
	}, nil
}

func (peers *peerPair) close() {
	_ = peers.sender.Close()
	_ = peers.receiver.Close()
}

func watchPeerState(
	name string,
	peer *webrtc.PeerConnection,
	updates chan<- webrtc.PeerConnectionState,
	output io.Writer,
) {
	peer.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		fmt.Fprintf(output, "%s state: %s\n", name, state)

		if updates != nil {
			select {
			case updates <- state:
			default:
			}
		}
	})
}

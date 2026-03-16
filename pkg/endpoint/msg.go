package endpoint

import "github.com/nats-io/nats.go/jetstream"

type Msg struct {
	jetstream.Msg

	Idx uint
}
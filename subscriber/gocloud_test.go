package subscriber

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"gocloud.dev/pubsub"
	"gocloud.dev/pubsub/driver"
)

type testSubscription struct {
	driver.Subscription
	acks  atomic.Int32
	nacks atomic.Int32
}

func (*testSubscription) ReceiveBatch(context.Context, int) ([]*driver.Message, error) {

	msg := &driver.Message{
		Body:  []byte("message"),
		AckID: "id",
	}

	return []*driver.Message{msg}, nil
}

func (*testSubscription) CanNack() bool {
	return true
}

func (*testSubscription) Close() error {
	return nil
}

func (s *testSubscription) SendAcks(_ context.Context, ids []driver.AckID) error {

	s.acks.Add(int32(len(ids)))
	return nil
}

func (s *testSubscription) SendNacks(_ context.Context, ids []driver.AckID) error {

	s.nacks.Add(int32(len(ids)))
	return nil
}

func TestFailedDeliveryIsNotAcknowledged(t *testing.T) {

	ctx := t.Context()
	test_driver := &testSubscription{}

	sub := &GoCloudSubscriber{
		subscription: pubsub.NewSubscription(test_driver, nil, nil),
	}

	failure := errors.New("publish failed")

	handle := func(context.Context, string) error {
		return failure
	}

	listen_err := sub.ListenFunc(ctx, handle)
	err := sub.Close()

	if err != nil {
		t.Fatal(err)
	}

	if !errors.Is(listen_err, failure) {
		t.Fatalf("Expected publishing failure, got %v", listen_err)
	}

	acks := test_driver.acks.Load()

	if acks != 0 {
		t.Fatalf("Expected no acknowledgments, got %d", acks)
	}

	nacks := test_driver.nacks.Load()

	if nacks != 1 {
		t.Fatalf("Expected one negative acknowledgment, got %d", nacks)
	}
}

func TestListenFuncCanceledContext(t *testing.T) {

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	test_driver := &testSubscription{}

	sub := &GoCloudSubscriber{
		subscription: pubsub.NewSubscription(test_driver, nil, nil),
	}

	handle := func(context.Context, string) error {
		t.Fatal("Did not expect message delivery after cancellation")
		return nil
	}

	listen_err := sub.ListenFunc(ctx, handle)
	err := sub.Close()

	if err != nil {
		t.Fatal(err)
	}

	if listen_err != nil {
		t.Fatalf("Expected nil error on canceled context, got %v", listen_err)
	}
}

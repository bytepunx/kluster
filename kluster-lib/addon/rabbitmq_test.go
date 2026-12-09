package addon

import (
	"strings"
	"testing"
)

func TestRabbitMQCredentialsData(t *testing.T) {
	got := rabbitmqCredentialsData("rmq-abc", "s3cret")
	want := map[string]string{
		RabbitMQCredentialsUsernameKey:      "rmq-abc",
		RabbitMQCredentialsPasswordKey:      "s3cret",
		RabbitMQCredentialsHostKey:          "rabbitmq.rabbitmq.svc.cluster.local",
		RabbitMQCredentialsAMQPURIKey:       "amqp://rmq-abc:s3cret@rabbitmq.rabbitmq.svc.cluster.local:5672/",
		RabbitMQCredentialsManagementURIKey: "http://rabbitmq.rabbitmq.svc.cluster.local:15672",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d keys %v, want %d", len(got), got, len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestTopologyOperatorConnectionData(t *testing.T) {
	creds := map[string][]byte{}
	for k, v := range rabbitmqCredentialsData("rmq-abc", "s3cret") {
		creds[k] = []byte(v)
	}
	got := topologyOperatorConnectionData(creds)
	want := map[string]string{
		"uri":      "http://rabbitmq.rabbitmq.svc.cluster.local:15672",
		"username": "rmq-abc",
		"password": "s3cret",
	}
	for k, v := range want {
		if string(got[k]) != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestRabbitMQValuesHaveNoKickrOrSignet(t *testing.T) {
	for _, banned := range []string{"kickr", "KICKR", "signet", "csi.spiffe.io"} {
		if strings.Contains(rabbitmqValues, banned) {
			t.Errorf("rabbitmqValues mentions %q; the broker must not depend on Signet (ADR-0009)", banned)
		}
	}
}

func TestGenerateRabbitMQBootstrapCredential(t *testing.T) {
	u1, p1, err := generateRabbitMQBootstrapCredential()
	if err != nil {
		t.Fatal(err)
	}
	u2, p2, err := generateRabbitMQBootstrapCredential()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u1, "rmq-") || u1 == "rmq-" {
		t.Errorf("username %q lacks a random rmq- suffix", u1)
	}
	if p1 == "" || u1 == u2 || p1 == p2 {
		t.Errorf("credentials are not fresh: %q/%q then %q/%q", u1, p1, u2, p2)
	}
}

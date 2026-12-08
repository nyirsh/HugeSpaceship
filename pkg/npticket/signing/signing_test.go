package signing

import (
	"github.com/HugeSpaceship/HugeSpaceship/pkg/npticket"
	"github.com/HugeSpaceship/HugeSpaceship/testdata"
	"testing"
)

func TestVerifyTicket(t *testing.T) {
	parser := npticket.NewParser(testdata.ExamplePSNTicket)
	ticket, err := parser.Parse()
	if err != nil {
		t.Error(err)
	}

	if !VerifyTicket(ticket) {
		t.Error("Ticket is not valid")
	}

	parser2 := npticket.NewParser(testdata.ExampleRPCNTicket)
	ticket2, err := parser2.Parse()
	if err != nil {
		t.Error(err)
	}

	if !VerifyTicket(ticket2) {
		t.Error("Ticket is not valid")
	}
}

func TestVerifyTicketRejectsTampering(t *testing.T) {
	for name, data := range map[string][]byte{"PSN": testdata.ExamplePSNTicket, "RPCN": testdata.ExampleRPCNTicket} {
		ticket, err := npticket.NewParser(data).Parse()
		if err != nil {
			t.Fatal(err)
		}
		tampered := append([]byte(nil), ticket.BodyHash...)
		tampered[0] ^= 1
		ticket.BodyHash = tampered
		if VerifyTicket(ticket) {
			t.Errorf("%s: a ticket with a changed body verified", name)
		}
	}
}

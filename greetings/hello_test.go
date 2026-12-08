package hello

import (
	"testing"
)

func Hello(name string) string {
	// If no name was given, return an error with a message.

	return name
}

// TestHelloName calls greetings.Hello with a name, checking
// for a valid return value.
func TestHello(t *testing.T) {
	msg := Hello("Gladys")

	if msg != "Gladys" {
		t.Error("sasa")
	}

}

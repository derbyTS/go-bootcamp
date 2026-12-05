package main

import "fmt"

// 1. Define the interface
type Notifier interface {
	Send(message string) error
}

// 2. Define the struct (often unexported if only exposed via the interface)
type emailNotifier struct {
	smtpServer string
}

// 3. Implement the interface methods on the struct
func (e *emailNotifier) Send(message string) error {
	fmt.Printf("Sending '%s' via %s\n", message, e.smtpServer)
	return nil
}

// 4. Write a constructor/function that returns the interface
func NewEmailNotifier(server string) Notifier {
	// Return a pointer to the struct, which satisfies the Notifier interface
	return &emailNotifier{
		smtpServer: server,
	}
}

func main() {
	// The caller receives the Notifier interface
	var n Notifier = NewEmailNotifier("https://example.com")
	n.Send("Hello, Go!")
}

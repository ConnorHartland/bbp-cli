package ui

import (
	"fmt"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner is a simple ANSI terminal spinner.
type Spinner struct {
	message string
	done    chan struct{}
	wg      sync.WaitGroup
}

// NewSpinner creates and starts a new spinner with the given message.
func NewSpinner(message string) *Spinner {
	s := &Spinner{
		message: message,
		done:    make(chan struct{}),
	}
	s.wg.Add(1)
	go s.run()
	return s
}

func (s *Spinner) run() {
	defer s.wg.Done()
	i := 0
	for {
		select {
		case <-s.done:
			// Clear the spinner line
			fmt.Print("\r\033[K")
			return
		default:
			frame := spinnerFrames[i%len(spinnerFrames)]
			fmt.Printf("\r%s %s", frame, s.message)
			i++
			time.Sleep(80 * time.Millisecond)
		}
	}
}

// Stop stops the spinner and clears the line.
func (s *Spinner) Stop() {
	close(s.done)
	s.wg.Wait()
}

// StopWithMessage stops the spinner and prints a final message.
func (s *Spinner) StopWithMessage(msg string) {
	close(s.done)
	s.wg.Wait()
	fmt.Println(msg)
}

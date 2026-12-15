package ocpp

// ocpp-go diagnostics may include complete frames, credentials and RFID tags.
// Emit only direction markers. Request errors are handled by the caller.
import "strings"

func (cs *CS) print(s string) {
	switch {
	case strings.HasPrefix(s, "sent JSON message to"):
		cs.log.TRACE.Println("OCPP frame sent")
	case strings.HasPrefix(s, "received JSON message from"):
		cs.log.TRACE.Println("OCPP frame received")
	}
}

func (cs *CS) Debug(args ...any) {
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			cs.print(s)
		}
	}
}

func (cs *CS) Debugf(f string, args ...any) {
	cs.print(f)
}

func (cs *CS) Info(args ...any) {
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			cs.print(s)
		}
	}
}

func (cs *CS) Infof(f string, args ...any) {
	cs.print(f)
}

func (cs *CS) Error(args ...any) {
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			cs.print(s)
		}
	}
}

func (cs *CS) Errorf(f string, args ...any) {
	cs.print(f)
}

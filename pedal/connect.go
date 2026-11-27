package pedal

import (
	"errors"
	"fmt"
	"regexp"

	"gitlab.com/gomidi/midi/v2/drivers"
)

var musicPort = regexp.MustCompile("^IR-200( [0-9]+)?$")

func selectPort[T drivers.Port](ports []T) (T, error) {
	var p T
	found := false
	for _, port := range ports {
		if !musicPort.MatchString(port.String()) {
			continue
		}
		if found {
			return p, errors.New("multiple IR-200 ports found; choose a pair with pedal.Open")
		}
		p, found = port, true
	}
	if !found {
		return p, errors.New("IR-200 music port unavailable")
	}
	return p, nil
}

// Connect finds the IR-200 music input and output on driver and opens a session.
// If more than one candidate exists in either direction, select ports explicitly
// and call Open.
func Connect(driver drivers.Driver) (*Session, error) {
	if driver == nil {
		return nil, errors.New("missing MIDI driver")
	}
	ins, err := driver.Ins()
	if err != nil {
		return nil, err
	}
	in, err := selectPort(ins)
	if err != nil {
		return nil, fmt.Errorf("input: %w", err)
	}
	outs, err := driver.Outs()
	if err != nil {
		return nil, err
	}
	out, err := selectPort(outs)
	if err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	return Open(in, out)
}

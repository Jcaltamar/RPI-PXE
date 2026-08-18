package domain

import (
	"net/netip"
	"unicode"
)

type ID string

func NewID(v string) (ID, error) {
	if v == "" || v == "." || v == ".." || len(v) > 64 {
		return "", NewError("validation", "identifier is required or too long")
	}
	for _, r := range v {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.') {
			return "", NewError("validation", "malformed identifier")
		}
	}
	return ID(v), nil
}

type DeviceIdentity struct {
	DeploymentID      ID
	Hostname, Address string
}

func (d DeviceIdentity) Validate() error {
	if _, err := NewID(string(d.DeploymentID)); err != nil || d.Hostname == "" {
		return NewError("validation", "invalid device identity")
	}
	if _, err := netip.ParseAddr(d.Address); err != nil {
		return NewError("validation", "invalid device address")
	}
	return nil
}

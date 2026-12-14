// Package rdm is the Shell's Remote Device Manager port, whose placeholder reports no devices so no node is copied (A.3.20.1 p.152).
package rdm

// Port is what the Remote devices Kernel module and the Shell need of the norm's RDM.
type Port interface {
	// Devices lists one class's registered devices in connection order.
	Devices(class string) []string
	// Accept reports whether the device a report came from owns the node at path.
	Accept(device, path string) bool
}

// Placeholder is the stand-in before the TV 3.0 WebServices bridge exists.
type Placeholder struct{}

func (Placeholder) Devices(string) []string { return nil }

func (Placeholder) Accept(string, string) bool { return true }

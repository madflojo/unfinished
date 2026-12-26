//go:build !linux && !darwin

package registry

// Permission bits alone cannot verify a Windows ACL.
func checkPrivate(string, bool) error { return ErrUnsafePath }

func publish(string, string) error { return ErrUnsafePath }

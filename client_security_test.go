package rdp

import (
	"testing"

	"github.com/bouncyball-git/gopher-rdp/protocol/sec"
	"github.com/bouncyball-git/gopher-rdp/protocol/x224"
)

// FIPS is offered where TLS encrypts, as mstsc does, and not where Standard
// RDP Security would have to use it: there is no 3DES here.
func TestFIPSIsOfferedOnlyWhereTLSEncrypts(t *testing.T) {
	for _, protocol := range []uint32{x224.ProtocolSSL, x224.ProtocolHybrid} {
		if clientEncryptionMethods(protocol)&sec.MethodFIPS == 0 {
			t.Errorf("protocol %#x: FIPS not offered", protocol)
		}
	}
	if clientEncryptionMethods(x224.ProtocolRDP)&sec.MethodFIPS != 0 {
		t.Error("FIPS offered under Standard RDP Security")
	}
}

package ipaddr

import (
	"net"
	"testing"
)

func TestGetMachineIPAddress(t *testing.T) {
	tests := []struct {
		name string
		want net.IP
	}{
		{
			name: "host address",
			want: net.ParseIP("192.168.0.101"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetMachineIPAddress(); got.String() != tt.want.String() {
				t.Errorf("GetMachineIPAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}

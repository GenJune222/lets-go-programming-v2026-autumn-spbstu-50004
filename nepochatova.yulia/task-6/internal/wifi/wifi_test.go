package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "github.com/GenJune222/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfacesFailure = errors.New("interfaces failure")

func parseTestMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return addr
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		ifaces  []*mdwifi.Interface
		want    []net.HardwareAddr
		wantErr error
	}{
		{
			name: "success",
			ifaces: []*mdwifi.Interface{
				{Name: "wlan0", HardwareAddr: parseTestMAC(t, "00:11:22:33:44:55")},
				{Name: "wlan1", HardwareAddr: parseTestMAC(t, "aa:bb:cc:dd:ee:ff")},
			},
			want: []net.HardwareAddr{
				parseTestMAC(t, "00:11:22:33:44:55"),
				parseTestMAC(t, "aa:bb:cc:dd:ee:ff"),
			},
		},
		{
			name:   "empty",
			ifaces: nil,
			want:   []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			want:    nil,
			wantErr: errInterfacesFailure,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(tc.ifaces, tc.wantErr).Once()

			service := mywifi.New(mockWiFi)
			got, err := service.GetAddresses()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		ifaces  []*mdwifi.Interface
		want    []string
		wantErr error
	}{
		{
			name: "success",
			ifaces: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:   "empty",
			ifaces: nil,
			want:   []string{},
		},
		{
			name:    "interfaces error",
			ifaces:  nil,
			want:    nil,
			wantErr: errInterfacesFailure,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(tc.ifaces, tc.wantErr).Once()

			service := mywifi.New(mockWiFi)
			got, err := service.GetNames()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

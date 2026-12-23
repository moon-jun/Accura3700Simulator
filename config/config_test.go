package config

import "testing"

// 실제 장비는 자기 IP의 3·4번째 옥텟을 Device Info 1/2로 보고한다.
func TestDeviceInfoUsesThirdAndFourthOctets(t *testing.T) {
	cases := []struct {
		ip     string
		want1  uint16
		want2  uint16
	}{
		{"192.168.10.20", 10, 20},
		{"192.168.1.100", 1, 100},
		{"10.0.0.5", 0, 5},
	}

	for _, c := range cases {
		s := ScenarioConfig{DeviceIP: c.ip}
		got1, got2 := s.DeviceInfo()
		if got1 != c.want1 || got2 != c.want2 {
			t.Fatalf("%s: got %d/%d, want %d/%d", c.ip, got1, got2, c.want1, c.want2)
		}
	}
}

func TestDeviceInfoRejectsMalformedIP(t *testing.T) {
	s := ScenarioConfig{DeviceIP: "not-an-ip"}
	if a, b := s.DeviceInfo(); a != 0 || b != 0 {
		t.Fatalf("got %d/%d, want 0/0", a, b)
	}
}

// 실제 장비처럼 IP 하나에 큐 하나가 기본이어야 한다.
func TestDefaultUsesSharedQueue(t *testing.T) {
	if !DefaultConfig().Devices.SharedQueue {
		t.Fatal("shared_queue should default to true")
	}
}

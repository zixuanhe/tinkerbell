package constant

import "testing"

func TestBootProfileSet(t *testing.T) {
	tests := map[string]struct {
		input   string
		want    BootProfile
		wantErr bool
	}{
		"empty defaults to legacy": {
			input: "",
			want:  BootProfileLegacy,
		},
		"legacy": {
			input: "legacy",
			want:  BootProfileLegacy,
		},
		"pxe-chainload-http": {
			input: "pxe-chainload-http",
			want:  BootProfilePXEChainloadHTTP,
		},
		"invalid": {
			input:   "bad-profile",
			wantErr: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var got BootProfile
			err := got.Set(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Set() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("Set() got %q, want %q", got, tt.want)
			}
		})
	}
}

package tagxl

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	helpers "github.com/truvami/decoder/pkg/common"
	"github.com/truvami/decoder/pkg/decoder"
	"github.com/truvami/decoder/pkg/solver"
)

func TestGNSSPowerModeFeature(t *testing.T) {
	tests := []struct {
		name     string
		port     uint8
		payload  string
		expected *uint8
	}{
		{name: "port 10 with power mode", port: 10, payload: "0002d30b070082491f11256718d9fe0ede190505070801", expected: helpers.Uint8Ptr(1)},       // pragma: allowlist secret
		{name: "port 10 without power mode", port: 10, payload: "0002d30b070082491f11256718d9fe0ede190505", expected: nil},                          // pragma: allowlist secret
		{name: "port 110 with power mode", port: 110, payload: "00020002d30b070082491f11256718d9fe0ede190505070802", expected: helpers.Uint8Ptr(2)}, // pragma: allowlist secret
		{name: "port 110 without power mode", port: 110, payload: "00020002d30b070082491f11256718d9fe0ede190505", expected: nil},                    // pragma: allowlist secret
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := NewTagXLv1Decoder(context.TODO(), solver.MockSolverV1{}, zap.NewNop())
			decoded, err := d.Decode(context.TODO(), test.payload, test.port)
			require.NoError(t, err)
			require.True(t, decoded.Is(decoder.FeatureGNSS))

			powerMode, ok := decoded.Data.(decoder.UplinkFeatureGNSSPowerMode)
			require.Truef(t, ok, "expected UplinkFeatureGNSSPowerMode, got %T", decoded.Data)
			assert.Equal(t, test.expected, powerMode.GetGNSSPowerMode())
		})
	}
}

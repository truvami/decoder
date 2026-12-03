package smartlabel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	helpers "github.com/truvami/decoder/pkg/common"
	"github.com/truvami/decoder/pkg/decoder"
	"github.com/truvami/decoder/pkg/solver"
	"github.com/truvami/decoder/pkg/solver/aws"
	"github.com/truvami/decoder/pkg/solver/loracloud"
	"go.uber.org/zap"
)

func startMockServer(handler http.Handler) *httptest.Server {
	server := httptest.NewServer(handler)
	return server
}

func TestDecode(t *testing.T) {

	http.HandleFunc("/api/v1/device/send", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// check if request body contains 10CE45FFFE00C7ED
		bodyString, _ := io.ReadAll(r.Body)
		if strings.Contains(string(bodyString), "10CE45FFFE00C7ED") {
			_, _ = w.Write([]byte("{\"invalid\": json}"))
			return
		}

		// get file from testdata
		file, err := os.Open("./response.json")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		defer func() { _ = file.Close() }()

		data, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		_, _ = w.Write(data)
	})

	server := startMockServer(nil)
	middleware, err := loracloud.NewLoracloudClient(context.TODO(), "access_token", zap.NewExample())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	middleware.BaseUrl = server.URL
	defer server.Close()

	f, _ := os.Open("./response.json")
	var exampleResponse loracloud.UplinkMsgResponse
	d, _ := io.ReadAll(f)
	err = json.Unmarshal(d, &exampleResponse)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		payload     string
		port        uint8
		devEui      string
		expected    any
		expectedErr string
	}{
		{
			payload: "0ca90dbd",
			port:    1,
			expected: Port1Payload{
				BatteryVoltage:      3.241,
				PhotovoltaicVoltage: 3.517,
			},
		},
		{
			payload: "0dfa0e1a",
			port:    1,
			expected: Port1Payload{
				BatteryVoltage:      3.578,
				PhotovoltaicVoltage: 3.610,
			},
		},
		{
			payload: "0e860ef7",
			port:    1,
			expected: Port1Payload{
				BatteryVoltage:      3.718,
				PhotovoltaicVoltage: 3.831,
			},
		},
		{
			payload: "0f501079",
			port:    1,
			expected: Port1Payload{
				BatteryVoltage:      3.920,
				PhotovoltaicVoltage: 4.217,
			},
		},
		{
			payload: "07fa69",
			port:    2,
			expected: Port2Payload{
				Temperature: 20.42,
				Humidity:    52.5,
			},
		},
		{
			payload: "074070",
			port:    2,
			expected: Port2Payload{
				Temperature: 18.56,
				Humidity:    56.0,
			},
		},
		{
			payload: "06947d",
			port:    2,
			expected: Port2Payload{
				Temperature: 16.84,
				Humidity:    62.5,
			},
		},
		{
			payload: "04da8d",
			port:    2,
			expected: Port2Payload{
				Temperature: 12.42,
				Humidity:    70.5,
			},
		},
		{
			payload: "00012c00780f000a03e8003c00781cf801000402",
			port:    4,
			expected: Port4Payload{
				DataRate:                   0,
				Acceleration:               false,
				Wifi:                       false,
				Gnss:                       false,
				SteadyInterval:             300,
				MovingInterval:             120,
				HeartbeatInterval:          15,
				AccelerationThreshold:      10,
				AccelerationDelay:          1000,
				TemperaturePollingInterval: 60,
				TemperatureUplinkInterval:  120,
				TemperatureUpperThreshold:  +28,
				TemperatureLowerThreshold:  -8,
				AccessPointsThreshold:      1,
				FirmwareVersionMajor:       0,
				FirmwareVersionMinor:       4,
				FirmwareVersionPatch:       2,
			},
		},
		{
			payload: "2a0258012c1e006403e8003c012c1ef602010307",
			port:    4,
			expected: Port4Payload{
				DataRate:                   2,
				Acceleration:               true,
				Wifi:                       false,
				Gnss:                       true,
				SteadyInterval:             600,
				MovingInterval:             300,
				HeartbeatInterval:          30,
				AccelerationThreshold:      100,
				AccelerationDelay:          1000,
				TemperaturePollingInterval: 60,
				TemperatureUplinkInterval:  300,
				TemperatureUpperThreshold:  +30,
				TemperatureLowerThreshold:  -10,
				AccessPointsThreshold:      2,
				FirmwareVersionMajor:       1,
				FirmwareVersionMinor:       3,
				FirmwareVersionPatch:       7,
			},
		},
		{
			payload: "1b04b002583c012c05dc003c025823f104020400",
			port:    4,
			expected: Port4Payload{
				DataRate:                   3,
				Acceleration:               true,
				Wifi:                       true,
				Gnss:                       false,
				SteadyInterval:             1200,
				MovingInterval:             600,
				HeartbeatInterval:          60,
				AccelerationThreshold:      300,
				AccelerationDelay:          1500,
				TemperaturePollingInterval: 60,
				TemperatureUplinkInterval:  600,
				TemperatureUpperThreshold:  +35,
				TemperatureLowerThreshold:  -15,
				AccessPointsThreshold:      4,
				FirmwareVersionMajor:       2,
				FirmwareVersionMinor:       4,
				FirmwareVersionPatch:       0,
			},
		},
		{
			payload: "3f0e1007087801c207d0003c04b028ec0603020c",
			port:    4,
			expected: Port4Payload{
				DataRate:                   7,
				Acceleration:               true,
				Wifi:                       true,
				Gnss:                       true,
				SteadyInterval:             3600,
				MovingInterval:             1800,
				HeartbeatInterval:          120,
				AccelerationThreshold:      450,
				AccelerationDelay:          2000,
				TemperaturePollingInterval: 60,
				TemperatureUplinkInterval:  1200,
				TemperatureUpperThreshold:  +40,
				TemperatureLowerThreshold:  -20,
				AccessPointsThreshold:      6,
				FirmwareVersionMajor:       3,
				FirmwareVersionMinor:       2,
				FirmwareVersionPatch:       12,
			},
		},
		{
			// Active GNSS fix near Zurich (tracker sample)
			payload: "0002d2eeb40081d77c10586a196afd0e74000009",
			port:    10,
			expected: Port10Payload{
				Moving:     false,
				Latitude:   47.3781,
				Longitude:  8.509308,
				Altitude:   418.4,
				Timestamp:  time.Date(2026, 5, 29, 10, 31, 25, 0, time.UTC),
				Battery:    3.7,
				TTF:        helpers.DurationPtr(0),
				PDOP:       helpers.Float64Ptr(0),
				Satellites: helpers.Uint8Ptr(9),
			},
		},
		{
			payload: "0002d308b50082457f16eb66c4a5cd0ed3000505",
			port:    10,
			expected: Port10Payload{
				Moving:     false,
				Latitude:   47.384757,
				Longitude:  8.537471,
				Altitude:   586.7,
				Timestamp:  time.Date(2024, 8, 20, 14, 18, 53, 0, time.UTC),
				Battery:    3.795,
				TTF:        helpers.DurationPtr(0),
				PDOP:       helpers.Float64Ptr(2.5),
				Satellites: helpers.Uint8Ptr(5),
			},
		},
		{
			payload: "0002d30b070082491f11256718d9fe0ede190505",
			port:    10,
			expected: Port10Payload{
				Moving:     false,
				Latitude:   47.385351,
				Longitude:  8.538399,
				Altitude:   438.9,
				Timestamp:  time.Date(2024, 10, 23, 11, 11, 58, 0, time.UTC),
				Battery:    3.806,
				PDOP:       helpers.Float64Ptr(2.5),
				Satellites: helpers.Uint8Ptr(5),
				TTF:        helpers.DurationPtr(25 * time.Second),
			},
		},
		{
			payload: "0002d30b070082491f11256718d9fe0e74190505",
			port:    10,
			expected: Port10Payload{
				Moving:     false,
				Latitude:   47.385351,
				Longitude:  8.538399,
				Altitude:   438.9,
				Timestamp:  time.Date(2024, 10, 23, 11, 11, 58, 0, time.UTC),
				Battery:    3.7,
				PDOP:       helpers.Float64Ptr(2.5),
				Satellites: helpers.Uint8Ptr(5),
				TTF:        helpers.DurationPtr(25 * time.Second),
			},
		},
		{
			payload:     "00deadbeef",
			port:        10,
			expected:    nil,
			expectedErr: "invalid payload length",
		},
		{
			payload: "0ca90dbd07fa69",
			port:    11,
			expected: Port11Payload{
				BatteryVoltage:      3.241,
				PhotovoltaicVoltage: 3.517,
				Temperature:         20.42,
				Humidity:            52.5,
			},
		},
		{
			payload: "0dfa0e1a074070",
			port:    11,
			expected: Port11Payload{
				BatteryVoltage:      3.578,
				PhotovoltaicVoltage: 3.610,
				Temperature:         18.56,
				Humidity:            56.0,
			},
		},
		{
			payload: "0e860ef706947d",
			port:    11,
			expected: Port11Payload{
				BatteryVoltage:      3.718,
				PhotovoltaicVoltage: 3.831,
				Temperature:         16.84,
				Humidity:            62.5,
			},
		},
		{
			payload: "0f50107904da8d",
			port:    11,
			expected: Port11Payload{
				BatteryVoltage:      3.920,
				PhotovoltaicVoltage: 4.217,
				Temperature:         12.42,
				Humidity:            70.5,
			},
		},
		{
			payload:  "87821f50490200b520fbe977844d222a3a14a89293956245cc75a9ca1bbc25ddf658542909",
			port:     192,
			devEui:   "10CE45FFFE00C7EC",
			expected: &exampleResponse,
		},
		{
			payload:     "87821f50490200b520fbe977844d222a3a14a89293956245cc75a9ca1bbc25ddf658542909",
			port:        192,
			devEui:      "10CE45FFFE00C7ED",
			expected:    nil,
			expectedErr: "invalid character 'j' looking for beginning of value",
		},
		{
			payload:     "00",
			port:        0,
			devEui:      "",
			expected:    nil,
			expectedErr: "port 0 not supported",
		},
		{
			payload: "0e1a0db60d520c260a96",
			port:    150,
			expected: Port150Payload{
				Battery100Voltage: 3.610,
				Battery80Voltage:  3.510,
				Battery60Voltage:  3.410,
				Battery40Voltage:  3.110,
				Battery20Voltage:  2.710,
			},
		},
		{
			payload: "0ed80e420dac0cb20b22",
			port:    150,
			expected: Port150Payload{
				Battery100Voltage: 3.800,
				Battery80Voltage:  3.650,
				Battery60Voltage:  3.500,
				Battery40Voltage:  3.250,
				Battery20Voltage:  2.850,
			},
		},
		{
			payload: "0f960e6a0e060d3e0bae",
			port:    150,
			expected: Port150Payload{
				Battery100Voltage: 3.990,
				Battery80Voltage:  3.690,
				Battery60Voltage:  3.590,
				Battery40Voltage:  3.390,
				Battery20Voltage:  2.990,
			},
		},
		{
			payload: "00d63385f8ee30c2d0a0382c2601db",
			port:    160,
			expected: Port160Payload{
				Tag:    byte(0x00),
				Moving: false,
				Rssi1:  -42,
				Mac1:   "3385f8ee30c2",
				Rssi2:  helpers.Int8Ptr(-48),
				Mac2:   helpers.StringPtr("a0382c2601db"),
			},
		},
		{
			payload: "64c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40",
			port:    161,
			expected: Port161Payload{
				Tag:    byte(0x64),
				Moving: true,
				Rssi1:  -56,
				Mac1:   "b5eded55a313",
				Rssi2:  helpers.Int8Ptr(-64),
				Mac2:   helpers.StringPtr("a0b8b5e86e31"),
				Rssi3:  helpers.Int8Ptr(-72),
				Mac3:   helpers.StringPtr("94a765f3ad40"),
			},
		},
		{
			payload: "68bae3ab00d63385f8ee30c2d0a0382c2601db",
			port:    162,
			expected: Port162Payload{
				Timestamp: time.Date(2025, 9, 5, 13, 20, 43, 0, time.UTC),
				Tag:       byte(0x00),
				Moving:    false,
				Rssi1:     -42,
				Mac1:      "3385f8ee30c2",
				Rssi2:     helpers.Int8Ptr(-48),
				Mac2:      helpers.StringPtr("a0382c2601db"),
			},
		},
		{
			payload: "68bae3ab64c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40",
			port:    163,
			expected: Port163Payload{
				Timestamp: time.Date(2025, 9, 5, 13, 20, 43, 0, time.UTC),
				Tag:       byte(0x64),
				Moving:    true,
				Rssi1:     -56,
				Mac1:      "b5eded55a313",
				Rssi2:     helpers.Int8Ptr(-64),
				Mac2:      helpers.StringPtr("a0b8b5e86e31"),
				Rssi3:     helpers.Int8Ptr(-72),
				Mac3:      helpers.StringPtr("94a765f3ad40"),
			},
		},
		{
			payload: "00d63385f8ee30c2d0a0382c2601db",
			port:    197,
			expected: Port197Payload{
				Tag:   byte(0x00),
				Rssi1: -42,
				Mac1:  "3385f8ee30c2",
				Rssi2: helpers.Int8Ptr(-48),
				Mac2:  helpers.StringPtr("a0382c2601db"),
			},
		},
		{
			payload: "64c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40",
			port:    197,
			expected: Port197Payload{
				Tag:   byte(0x64),
				Rssi1: -56,
				Mac1:  "b5eded55a313",
				Rssi2: helpers.Int8Ptr(-64),
				Mac2:  helpers.StringPtr("a0b8b5e86e31"),
				Rssi3: helpers.Int8Ptr(-72),
				Mac3:  helpers.StringPtr("94a765f3ad40"),
			},
		},
		{
			payload: "aebd6fbcfdd76434bb7e7cbff22fc5b900dc0af60588b7010161302d9cb51bf1f8d1a97b",
			port:    197,
			expected: Port197Payload{
				Tag:   byte(0xae),
				Rssi1: -67,
				Mac1:  "6fbcfdd76434",
				Rssi2: helpers.Int8Ptr(-69),
				Mac2:  helpers.StringPtr("7e7cbff22fc5"),
				Rssi3: helpers.Int8Ptr(-71),
				Mac3:  helpers.StringPtr("00dc0af60588"),
				Rssi4: helpers.Int8Ptr(-73),
				Mac4:  helpers.StringPtr("010161302d9c"),
				Rssi5: helpers.Int8Ptr(-75),
				Mac5:  helpers.StringPtr("1bf1f8d1a97b"),
			},
		},
		{
			payload: "fdb7218f6c166fadb359ea3bdec77daff72faac81784ab263386a455d3a73592a063900ba262b95a6ffc86",
			port:    197,
			expected: Port197Payload{
				Tag:   byte(0xfd),
				Rssi1: -73,
				Mac1:  "218f6c166fad",
				Rssi2: helpers.Int8Ptr(-77),
				Mac2:  helpers.StringPtr("59ea3bdec77d"),
				Rssi3: helpers.Int8Ptr(-81),
				Mac3:  helpers.StringPtr("f72faac81784"),
				Rssi4: helpers.Int8Ptr(-85),
				Mac4:  helpers.StringPtr("263386a455d3"),
				Rssi5: helpers.Int8Ptr(-89),
				Mac5:  helpers.StringPtr("3592a063900b"),
				Rssi6: helpers.Int8Ptr(-94),
				Mac6:  helpers.StringPtr("62b95a6ffc86"),
			},
		},
	}

	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()

	for _, test := range tests {
		t.Run(fmt.Sprintf("TestPort%vWith%v", test.port, test.payload), func(t *testing.T) {
			decoder := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, logger)
			got, err := decoder.Decode(context.TODO(), test.payload, test.port)
			if err != nil && len(test.expectedErr) == 0 {
				t.Fatalf("unexpected error: %v", err)
			}

			t.Logf("got %v", got)

			if got != nil && !reflect.DeepEqual(got.Data, test.expected) && len(test.expectedErr) == 0 {
				t.Errorf("expected: %v, got: %v", test.expected, got)
			}

			if len(test.expectedErr) > 0 && err != nil && !strings.Contains(err.Error(), test.expectedErr) {
				t.Errorf("expected error: %v, got: %v", test.expectedErr, err)
			}
		})
	}
}

func TestDecodeWithNoopSolver(t *testing.T) {
	tests := []struct {
		payload string
		port    uint8
		devEui  string
	}{
		{
			payload: "87821f50490200b520fbe977844d222a3a14a89293956245cc75a9ca1bbc25ddf658542909",
			port:    192,
			devEui:  "10CE45FFFE00C7EC",
		},
		{
			payload: "87821f50490200b520fbe977844d222a3a14a89293956245cc75a9ca1bbc25ddf658542909",
			port:    192,
			devEui:  "10CE45FFFE00C7ED",
		},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("TestPort%vWith%v", test.port, test.payload), func(t *testing.T) {
			decoder := NewSmartLabelv1Decoder(context.TODO(), solver.NoopSolver{}, zap.NewNop())
			got, err := decoder.Decode(context.TODO(), test.payload, test.port)

			assert.NotNil(t, got)
			assert.NoError(t, err)
		})
	}
}

func TestPort10Features(t *testing.T) {
	d := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, zap.NewNop())
	decoded, err := d.Decode(context.TODO(), "0002d30b070082491f11256718d9fe0ede190505", 10)
	assert.NoError(t, err)
	assert.NotNil(t, decoded)

	assert.True(t, decoded.Is(decoder.FeatureGNSS))
	assert.True(t, decoded.Is(decoder.FeatureTimestamp))
	assert.True(t, decoded.Is(decoder.FeatureBattery))
	assert.False(t, decoded.Is(decoder.FeatureMoving))
	assert.False(t, decoded.Is(decoder.FeatureDutyCycle))
	assert.False(t, decoded.Is(decoder.FeatureConfigChange))

	payload, ok := decoded.Data.(Port10Payload)
	assert.True(t, ok)
	assert.Equal(t, false, payload.Moving)
}

func TestInvalidPort(t *testing.T) {
	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()
	decoder := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, logger)
	_, err := decoder.Decode(context.TODO(), "00", 0)
	if err == nil || !errors.Is(err, helpers.ErrPortNotSupported) {
		t.Fatal("expected port not supported")
	}
}

func TestPayloadTooShort(t *testing.T) {
	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()
	decoder := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, logger)
	_, err := decoder.Decode(context.TODO(), "0ff0", 1)

	if err == nil || !errors.Is(err, helpers.ErrPayloadTooShort) {
		t.Fatal("expected error payload too short")
	}
}

func TestPayloadTooLong(t *testing.T) {
	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()
	decoder := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, logger)
	_, err := decoder.Decode(context.TODO(), "0ff00ff00ff0", 1)

	if err == nil || !errors.Is(err, helpers.ErrPayloadTooLong) {
		t.Fatal("expected error payload too long")
	}
}

func TestFeatures(t *testing.T) {
	tests := []struct {
		payload         string
		port            uint8
		allowNoFeatures bool
		beacons         uint8
	}{
		{
			payload: "0f501079",
			port:    1,
		},
		{
			payload: "04da8d",
			port:    2,
		},
		{
			payload: "3f0e1007087801c207d0003c04b028ec0603020c",
			port:    4,
		},
		{
			payload: "0002d30b070082491f11256718d9fe0ede190505",
			port:    10,
		},
		{
			payload: "0f50107904da8d",
			port:    11,
		},
		{
			payload:         "0ed80e420dac0cb20b22",
			port:            150,
			allowNoFeatures: true,
		},
		{
			payload: "00d63385f8ee30c2d0a0382c2601db",
			port:    160,
			beacons: 2,
		},
		{
			payload: "00c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40b0001122334455a866778899aabba0ccddeeff0011", // pragma: allowlist secret
			port:    160,
			beacons: 6,
		},
		{
			payload: "64c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40",
			port:    161,
			beacons: 3,
		},
		{
			payload: "68bae3ab00d63385f8ee30c2d0a0382c2601db",
			port:    162,
			beacons: 2,
		},
		{
			payload: "68bae3ab64c8b5eded55a313c0a0b8b5e86e31b894a765f3ad40",
			port:    163,
			beacons: 3,
		},
		{
			payload: "6b0842e50103c358c3560aa0ad", // pragma: allowlist secret
			port:    164,
			beacons: 1,
		},
		{
			payload: "6b0842e50103c358c3560aa0adc109158e", // pragma: allowlist secret
			port:    164,
			beacons: 2,
		},
		{
			payload: "6b0842e50103c358c3560aa0adc109158ec10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392b", // pragma: allowlist secret
			port:    164,
			beacons: 21,
		},
		{
			payload: "6b0842e50103c358c3560aa0adc109158ec10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392bc10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392b", // pragma: allowlist secret
			port:    164,
			beacons: 40,
		},
		{
			payload: "6b0842e50103c358c3560aa0adc109158ec10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392bc10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392bc10aa9e5c10a0aa6c109fbd6c00972bcbf0918a0be095881bd09d548bc08d460bc092128bb08f6bbbb09dfc3ba095a32b6095781b60a0d64b509ff0eb4091510b30a1473b30a3493ad0a392b", // pragma: allowlist secret
			port:    164,
			beacons: 59,
		},
		{
			payload: "87821f50490200b520fbe977844d222a3a14a89293956245cc75a9ca1bbc25ddf658542909",
			port:    192,
		},
		{
			payload: "fdb7218f6c166fadb359ea3bdec77daff72faac81784ab263386a455d3a73592a063900ba262b95a6ffc86",
			port:    197,
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/device/send", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
				"result": {
					"deveui": "927da4b72110927d",
					"position_solution": {
							"llh": [51.49278, 0.0212, 83.93],
							"accuracy": 20.7,
							"gdop": 2.48,
							"capture_time_utc": 1722433373.18046
					},
					"operation": "gnss"
				}
			}`))
	})

	server := startMockServer(mux)
	middleware, err := loracloud.NewLoracloudClient(context.TODO(), "access_token", zap.NewExample())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	middleware.BaseUrl = server.URL
	defer server.Close()

	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()

	for _, test := range tests {
		t.Run(fmt.Sprintf("TestFeaturesWithPort%vAndPayload%v", test.port, test.payload), func(t *testing.T) {
			d := NewSmartLabelv1Decoder(
				context.TODO(),
				solver.MockSolverV1{
					Data: decoder.NewDecodedUplink([]decoder.Feature{decoder.FeatureWiFi}, Port197Payload{}),
				},
				logger,
			)
			decodedPayload, err := d.Decode(context.TODO(), test.payload, test.port)
			if err != nil {
				t.Fatalf("error %s", err)
			}

			if len(decodedPayload.GetFeatures()) == 0 && !test.allowNoFeatures {
				t.Error("expected features, got none")
			}

			if decodedPayload.Is(decoder.FeatureTimestamp) {
				timestamp, ok := decodedPayload.Data.(decoder.UplinkFeatureTimestamp)
				if !ok {
					t.Fatalf("expected UplinkFeatureTimestamp, got %T", decodedPayload)
				}
				if timestamp.GetTimestamp() == nil {
					t.Fatalf("expected non nil timestamp")
				}
			}

			if decodedPayload.Is(decoder.FeatureGNSS) {
				gnss, ok := decodedPayload.Data.(decoder.UplinkFeatureGNSS)
				if !ok {
					t.Fatalf("expected UplinkFeatureGNSS, got %T", decodedPayload)
				}
				if gnss.GetLatitude() == 0 {
					t.Fatalf("expected non zero latitude")
				}
				if gnss.GetLongitude() == 0 {
					t.Fatalf("expected non zero longitude")
				}
				if gnss.GetAltitude() == 0 {
					t.Fatalf("expected non zero altitude")
				}
				// call function to check if it panics
				gnss.GetAltitude()
				gnss.GetPDOP()
				gnss.GetSatellites()
				gnss.GetTTF()
				gnss.GetAccuracy()
			}
			if decodedPayload.Is(decoder.FeatureBattery) {
				batteryVoltage, ok := decodedPayload.Data.(decoder.UplinkFeatureBattery)
				if !ok {
					t.Fatalf("expected UplinkFeatureBattery, got %T", decodedPayload)
				}
				if batteryVoltage.GetBatteryVoltage() == 0 {
					t.Fatalf("expected non zero battery voltage")
				}
				// call function to check if it panics
				batteryVoltage.GetLowBattery()
			}
			if decodedPayload.Is(decoder.FeatureWiFi) {
				wifi, ok := decodedPayload.Data.(decoder.UplinkFeatureWiFi)
				if !ok {
					t.Fatalf("expected UplinkFeatureWiFi, got %T", decodedPayload)
				}
				if wifi.GetAccessPoints() == nil {
					t.Fatalf("expected non nil access points")
				}
			}
			if decodedPayload.Is(decoder.FeatureBle) {
				ble, ok := decodedPayload.Data.(decoder.UplinkFeatureBle)
				if !ok {
					t.Fatalf("expected UplinkFeatureBle, got %T", decodedPayload)
				}
				if ble.GetBeacons() == nil {
					t.Fatalf("expected non nil beacons")
				}
				if test.beacons != 0 && uint8(len(ble.GetBeacons())) != test.beacons {
					t.Fatalf("expected %d beacons but received %d beacons", test.beacons, uint8(len(ble.GetBeacons())))
				}
			}
			if decodedPayload.Is(decoder.FeaturePhotovoltaic) {
				photovoltaicVoltage, ok := decodedPayload.Data.(decoder.UplinkFeaturePhotovoltaic)
				if !ok {
					t.Fatalf("expected UplinkFeaturePhotovoltaic, got %T", decodedPayload)
				}
				if photovoltaicVoltage.GetPhotovoltaicVoltage() == 0 {
					t.Fatalf("expected non zero photovoltaic voltage")
				}
			}
			if decodedPayload.Is(decoder.FeatureTemperature) {
				temperature, ok := decodedPayload.Data.(decoder.UplinkFeatureTemperature)
				if !ok {
					t.Fatalf("expected UplinkFeatureTemperature, got %T", decodedPayload)
				}
				if temperature.GetTemperature() == 0 {
					t.Fatalf("expected non zero temperature")
				}
			}
			if decodedPayload.Is(decoder.FeatureHumidity) {
				humidity, ok := decodedPayload.Data.(decoder.UplinkFeatureHumidity)
				if !ok {
					t.Fatalf("expected UplinkFeatureHumidity, got %T", decodedPayload)
				}
				if humidity.GetHumidity() == 0 {
					t.Fatalf("expected non zero humidity")
				}
			}
			if decodedPayload.Is(decoder.FeatureConfig) {
				config, ok := decodedPayload.Data.(decoder.UplinkFeatureConfig)
				if !ok {
					t.Fatalf("expected UplinkFeatureConfig, got %T", decodedPayload)
				}
				// call functions to check if it panics
				config.GetBle()
				config.GetGnss()
				config.GetWifi()
				config.GetAcceleration()
				config.GetMovingInterval()
				config.GetSteadyInterval()
				config.GetConfigInterval()
				config.GetGnssTimeout()
				config.GetAccelerometerThreshold()
				config.GetAccelerometerDelay()
				config.GetBatteryInterval()
				config.GetRejoinInterval()
				config.GetLowLightThreshold()
				config.GetHighLightThreshold()
				config.GetLowTemperatureThreshold()
				config.GetHighTemperatureThreshold()
				config.GetAccessPointsThreshold()
				config.GetBatchSize()
				config.GetBufferSize()
			}
			if decodedPayload.Is(decoder.FeatureFirmwareVersion) {
				firmwareVersion, ok := decodedPayload.Data.(decoder.UplinkFeatureFirmwareVersion)
				if !ok {
					t.Fatalf("expected UplinkFeatureFirmwareVersion, got %T", decodedPayload)
				}
				if firmwareVersion.GetFirmwareVersion() == nil {
					t.Fatalf("expected non nil firmware version")
				}
				firmwareVersion.GetFirmwareHash()
			}
		})
	}
}

func TestMarshal(t *testing.T) {
	tests := []struct {
		payload  string
		port     uint8
		expected []string
	}{
		{
			payload:  "0f501079",
			port:     1,
			expected: []string{"\"batteryVoltage\": 3.92", "\"photovoltaicVoltage\": 4.217"},
		},
		{
			payload:  "04da8d",
			port:     2,
			expected: []string{"\"temperature\": 12.42", "\"humidity\": 70.5"},
		},
		{
			payload:  "3f0e1007087801c207d0003c04b028ec0603020c",
			port:     4,
			expected: []string{"\"dataRate\": \"automatic-wide\"", "\"gnss\": true", "\"temperatureUpperThreshold\": 40", "\"temperatureLowerThreshold\": -20"},
		},
		{
			payload:  "0002d30b070082491f11256718d9fe0ede190505",
			port:     10,
			expected: []string{"\"moving\": false", "\"latitude\": 47.385351", "\"battery\": \"3.806v\"", "\"satellites\": 5"},
		},
		{
			payload:  "0f50107904da8d",
			port:     11,
			expected: []string{"\"batteryVoltage\": 3.92", "\"temperature\": 12.42"},
		},
		{
			payload:  "0ed80e420dac0cb20b22",
			port:     150,
			expected: []string{"\"battery100Voltage\": 3.8", "\"battery20Voltage\": 2.85"},
		},
		{
			payload:  "fdb7218f6c166fadb359ea3bdec77daff72faac81784ab263386a455d3a73592a063900ba262b95a6ffc86",
			port:     197,
			expected: []string{"\"tag\": 253", "\"mac1\": \"218f6c166fad\"", "\"rssi1\": -73"},
		},
	}

	logger := zap.NewExample()
	defer func() {
		_ = logger.Sync() // Flushes buffer, if any
	}()

	for _, test := range tests {
		t.Run(fmt.Sprintf("TestMarshalWithPort%vAndPayload%v", test.port, test.payload), func(t *testing.T) {
			decoder := NewSmartLabelv1Decoder(context.TODO(), solver.MockSolverV1{}, logger)

			data, _ := decoder.Decode(context.TODO(), test.payload, test.port)

			marshaled, err := json.MarshalIndent(map[string]any{
				"data": data.Data,
			}, "", "   ")

			if err != nil {
				t.Fatalf("marshalling json failed because %s", err)
			}

			t.Logf("%s\n", marshaled)

			for _, value := range test.expected {
				fmt.Printf("value:%s\n", value)
				if !strings.Contains(string(marshaled), value) {
					t.Fatalf("expected to find %s\n", value)
				}
			}
		})
	}
}

func TestDataRate(t *testing.T) {
	tests := []struct {
		data     Port4Payload
		expected any
	}{
		{
			data:     Port4Payload{DataRate: 0},
			expected: decoder.DataRateBlazing,
		},
		{
			data:     Port4Payload{DataRate: 1},
			expected: decoder.DataRateFast,
		},
		{
			data:     Port4Payload{DataRate: 2},
			expected: decoder.DataRateQuick,
		},
		{
			data:     Port4Payload{DataRate: 3},
			expected: decoder.DataRateModerate,
		},
		{
			data:     Port4Payload{DataRate: 4},
			expected: decoder.DataRateSlow,
		},
		{
			data:     Port4Payload{DataRate: 5},
			expected: decoder.DataRateGlacial,
		},
		{
			data:     Port4Payload{DataRate: 6},
			expected: decoder.DataRateAutomaticNarrow,
		},
		{
			data:     Port4Payload{DataRate: 7},
			expected: decoder.DataRateAutomaticWide,
		},
		{
			data:     Port4Payload{DataRate: 8},
			expected: nil,
		},
	}

	for _, test := range tests {
		t.Run("TestDataRate", func(t *testing.T) {
			result := test.data.GetDataRate()
			if test.expected != nil && (result == nil || test.expected != *result) || test.expected == nil && result != nil {
				t.Errorf("expected %v, received %v", test.expected, result)
			}
		})
	}
}

func TestNewSmartLabelv1DecoderWithNilSolver(t *testing.T) {
	assert.Panics(t, func() {
		NewSmartLabelv1Decoder(context.TODO(), nil, zap.NewExample())
	}, "NewSmartLabelv1Decoder should panic when solver is nil")
}

func TestSmartLabelv1Solver(t *testing.T) {
	tests := []struct {
		port        uint8
		payload     string
		expected    any
		expectedErr string
	}{
		{
			port:        192,
			payload:     "deadbeef",
			expected:    nil,
			expectedErr: "solver failed",
		},
	}
	solver, err := aws.NewAwsPositionEstimateClient(context.TODO(), zap.NewExample())
	if err != nil {
		t.Fatalf("failed to create aws solver %v", err)
	}
	decoder := NewSmartLabelv1Decoder(context.TODO(), solver, zap.NewExample())
	for _, test := range tests {
		received, err := decoder.Decode(context.TODO(), test.payload, test.port)
		if received != test.expected && received != nil && test.expected != nil {
			t.Errorf("expected %v", test.expected)
			t.Errorf("received %v", received)
		}
		if test.expectedErr != "" && (err == nil || !strings.Contains(err.Error(), test.expectedErr)) {
			t.Errorf("expected %v", test.expectedErr)
			t.Errorf("received %v", err)
		}
	}
}

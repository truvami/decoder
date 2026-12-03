package smartlabel

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/truvami/decoder/pkg/common"
	"github.com/truvami/decoder/pkg/decoder"
	"github.com/truvami/decoder/pkg/solver"
	"go.uber.org/zap"
)

type Option func(*SmartLabelv1Decoder)

type SmartLabelv1Decoder struct {
	skipValidation bool
	logger         *zap.Logger

	solver         solver.SolverV1
	fallbackSolver solver.SolverV1
}

func NewSmartLabelv1Decoder(ctx context.Context, solver solver.SolverV1, logger *zap.Logger, options ...Option) decoder.Decoder {
	if solver == nil {
		logger.Panic("solver cannot be nil", zap.String("decoder", "SmartLabelv1Decoder"))
	}

	smartLabelv1Decoder := &SmartLabelv1Decoder{
		logger:         logger,
		solver:         solver,
		fallbackSolver: nil,
	}

	for _, option := range options {
		option(smartLabelv1Decoder)
	}

	return smartLabelv1Decoder
}

func WithSkipValidation(skipValidation bool) Option {
	return func(t *SmartLabelv1Decoder) {
		t.skipValidation = skipValidation
	}
}

func WithFallbackSolver(fallbackSolver solver.SolverV1) Option {
	return func(t *SmartLabelv1Decoder) {
		t.fallbackSolver = fallbackSolver
	}
}

// https://docs.truvami.com/docs/payloads/smartlabel
func (t SmartLabelv1Decoder) getConfig(port uint8, payload []byte) (common.PayloadConfig, error) {
	switch port {
	case 1:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "BatteryVoltage", Start: 0, Length: 2, Transform: battery},
				{Name: "PhotovoltaicVoltage", Start: 2, Length: 2, Transform: photovoltaic},
			},
			TargetType: reflect.TypeOf(Port1Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBattery, decoder.FeaturePhotovoltaic},
		}, nil
	case 2:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Temperature", Start: 0, Length: 2, Transform: temperature},
				{Name: "Humidity", Start: 2, Length: 1, Transform: humidity},
			},
			TargetType: reflect.TypeOf(Port2Payload{}),
			Features:   []decoder.Feature{decoder.FeatureTemperature, decoder.FeatureHumidity},
		}, nil
	case 4:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "DataRate", Start: 0, Length: 1, Transform: func(v any) any {
					return v.([]byte)[0] & 0x7
				}},
				{Name: "Acceleration", Start: 0, Length: 1, Transform: func(v any) any {
					return ((v.([]byte)[0] >> 3) & 0x1) != 0
				}},
				{Name: "Wifi", Start: 0, Length: 1, Transform: func(v any) any {
					return ((v.([]byte)[0] >> 4) & 0x1) != 0
				}},
				{Name: "Gnss", Start: 0, Length: 1, Transform: func(v any) any {
					return ((v.([]byte)[0] >> 5) & 0x1) != 0
				}},
				{Name: "SteadyInterval", Start: 1, Length: 2},
				{Name: "MovingInterval", Start: 3, Length: 2},
				{Name: "HeartbeatInterval", Start: 5, Length: 1},
				{Name: "AccelerationThreshold", Start: 6, Length: 2},
				{Name: "AccelerationDelay", Start: 8, Length: 2},
				{Name: "TemperaturePollingInterval", Start: 10, Length: 2},
				{Name: "TemperatureUplinkInterval", Start: 12, Length: 2},
				{Name: "TemperatureUpperThreshold", Start: 14, Length: 1},
				{Name: "TemperatureLowerThreshold", Start: 15, Length: 1},
				{Name: "AccessPointsThreshold", Start: 16, Length: 1},
				{Name: "FirmwareVersionMajor", Start: 17, Length: 1, Optional: true}, // FIXME: after firmware changes field will be required
				{Name: "FirmwareVersionMinor", Start: 18, Length: 1, Optional: true}, // FIXME: after firmware changes field will be required
				{Name: "FirmwareVersionPatch", Start: 19, Length: 1, Optional: true}, // FIXME: after firmware changes field will be required
			},
			TargetType: reflect.TypeOf(Port4Payload{}),
			Features:   []decoder.Feature{decoder.FeatureConfig, decoder.FeatureFirmwareVersion},
		}, nil
	case 10:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Moving", Start: 0, Length: 1, Transform: moving},
				{Name: "Latitude", Start: 1, Length: 4, Transform: latitude},
				{Name: "Longitude", Start: 5, Length: 4, Transform: longitude},
				{Name: "Altitude", Start: 9, Length: 2, Transform: altitude},
				{Name: "Timestamp", Start: 11, Length: 4, Transform: timestamp},
				{Name: "Battery", Start: 15, Length: 2, Transform: battery},
				{Name: "TTF", Start: 17, Length: 1, Transform: ttf},
				{Name: "PDOP", Start: 18, Length: 1, Transform: pdop},
				{Name: "Satellites", Start: 19, Length: 1},
			},
			TargetType: reflect.TypeOf(Port10Payload{}),
			Features:   []decoder.Feature{decoder.FeatureGNSS, decoder.FeatureTimestamp, decoder.FeatureBattery},
		}, nil
	case 11:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "BatteryVoltage", Start: 0, Length: 2, Transform: battery},
				{Name: "PhotovoltaicVoltage", Start: 2, Length: 2, Transform: photovoltaic},
				{Name: "Temperature", Start: 4, Length: 2, Transform: temperature},
				{Name: "Humidity", Start: 6, Length: 1, Transform: humidity},
			},
			TargetType: reflect.TypeOf(Port11Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBattery, decoder.FeaturePhotovoltaic, decoder.FeatureTemperature, decoder.FeatureHumidity},
		}, nil
	case 150:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Battery100Voltage", Start: 0, Length: 2, Transform: func(v any) any {
					return float32(common.BytesToUint16(v.([]byte))) / 1000
				}},
				{Name: "Battery80Voltage", Start: 2, Length: 2, Transform: func(v any) any {
					return float32(common.BytesToUint16(v.([]byte))) / 1000
				}},
				{Name: "Battery60Voltage", Start: 4, Length: 2, Transform: func(v any) any {
					return float32(common.BytesToUint16(v.([]byte))) / 1000
				}},
				{Name: "Battery40Voltage", Start: 6, Length: 2, Transform: func(v any) any {
					return float32(common.BytesToUint16(v.([]byte))) / 1000
				}},
				{Name: "Battery20Voltage", Start: 8, Length: 2, Transform: func(v any) any {
					return float32(common.BytesToUint16(v.([]byte))) / 1000
				}},
			},
			TargetType: reflect.TypeOf(Port150Payload{}),
			Features:   []decoder.Feature{},
		}, nil
	case 160:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Tag", Start: 0, Length: 1},
				{Name: "Moving", Start: 0, Length: 1, Transform: alwaysFalse},
				{Name: "Rssi1", Start: 1, Length: 1},
				{Name: "Mac1", Start: 2, Length: 6, Hex: true},
				{Name: "Rssi2", Start: 8, Length: 1, Optional: true},
				{Name: "Mac2", Start: 9, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi3", Start: 15, Length: 1, Optional: true},
				{Name: "Mac3", Start: 16, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi4", Start: 22, Length: 1, Optional: true},
				{Name: "Mac4", Start: 23, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi5", Start: 29, Length: 1, Optional: true},
				{Name: "Mac5", Start: 30, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi6", Start: 36, Length: 1, Optional: true},
				{Name: "Mac6", Start: 37, Length: 6, Optional: true, Hex: true},
			},
			TargetType: reflect.TypeOf(Port160Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBle, decoder.FeatureMoving},
		}, nil
	case 161:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Tag", Start: 0, Length: 1},
				{Name: "Moving", Start: 0, Length: 1, Transform: alwaysTrue},
				{Name: "Rssi1", Start: 1, Length: 1},
				{Name: "Mac1", Start: 2, Length: 6, Hex: true},
				{Name: "Rssi2", Start: 8, Length: 1, Optional: true},
				{Name: "Mac2", Start: 9, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi3", Start: 15, Length: 1, Optional: true},
				{Name: "Mac3", Start: 16, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi4", Start: 22, Length: 1, Optional: true},
				{Name: "Mac4", Start: 23, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi5", Start: 29, Length: 1, Optional: true},
				{Name: "Mac5", Start: 30, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi6", Start: 36, Length: 1, Optional: true},
				{Name: "Mac6", Start: 37, Length: 6, Optional: true, Hex: true},
			},
			TargetType: reflect.TypeOf(Port161Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBle, decoder.FeatureMoving},
		}, nil
	case 162:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Timestamp", Start: 0, Length: 4, Transform: timestamp},
				{Name: "Tag", Start: 4, Length: 1},
				{Name: "Moving", Start: 4, Length: 1, Transform: alwaysFalse},
				{Name: "Rssi1", Start: 5, Length: 1},
				{Name: "Mac1", Start: 6, Length: 6, Hex: true},
				{Name: "Rssi2", Start: 12, Length: 1, Optional: true},
				{Name: "Mac2", Start: 13, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi3", Start: 19, Length: 1, Optional: true},
				{Name: "Mac3", Start: 20, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi4", Start: 26, Length: 1, Optional: true},
				{Name: "Mac4", Start: 27, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi5", Start: 33, Length: 1, Optional: true},
				{Name: "Mac5", Start: 34, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi6", Start: 40, Length: 1, Optional: true},
				{Name: "Mac6", Start: 41, Length: 6, Optional: true, Hex: true},
			},
			TargetType: reflect.TypeOf(Port162Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBle, decoder.FeatureMoving, decoder.FeatureTimestamp},
		}, nil
	case 163:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Timestamp", Start: 0, Length: 4, Transform: timestamp},
				{Name: "Tag", Start: 4, Length: 1},
				{Name: "Moving", Start: 4, Length: 1, Transform: alwaysTrue},
				{Name: "Rssi1", Start: 5, Length: 1},
				{Name: "Mac1", Start: 6, Length: 6, Hex: true},
				{Name: "Rssi2", Start: 12, Length: 1, Optional: true},
				{Name: "Mac2", Start: 13, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi3", Start: 19, Length: 1, Optional: true},
				{Name: "Mac3", Start: 20, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi4", Start: 26, Length: 1, Optional: true},
				{Name: "Mac4", Start: 27, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi5", Start: 33, Length: 1, Optional: true},
				{Name: "Mac5", Start: 34, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi6", Start: 40, Length: 1, Optional: true},
				{Name: "Mac6", Start: 41, Length: 6, Optional: true, Hex: true},
			},
			TargetType: reflect.TypeOf(Port163Payload{}),
			Features:   []decoder.Feature{decoder.FeatureBle, decoder.FeatureMoving, decoder.FeatureTimestamp},
		}, nil
	case 164:
		return port164PayloadConfig(payload)
	case 197:
		return common.PayloadConfig{
			Fields: []common.FieldConfig{
				{Name: "Tag", Start: 0, Length: 1},
				{Name: "Rssi1", Start: 1, Length: 1},
				{Name: "Mac1", Start: 2, Length: 6, Hex: true},
				{Name: "Rssi2", Start: 8, Length: 1, Optional: true},
				{Name: "Mac2", Start: 9, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi3", Start: 15, Length: 1, Optional: true},
				{Name: "Mac3", Start: 16, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi4", Start: 22, Length: 1, Optional: true},
				{Name: "Mac4", Start: 23, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi5", Start: 29, Length: 1, Optional: true},
				{Name: "Mac5", Start: 30, Length: 6, Optional: true, Hex: true},
				{Name: "Rssi6", Start: 36, Length: 1, Optional: true},
				{Name: "Mac6", Start: 37, Length: 6, Optional: true, Hex: true},
			},
			TargetType: reflect.TypeOf(Port197Payload{}),
			Features:   []decoder.Feature{decoder.FeatureWiFi},
		}, nil
	default:
		return common.PayloadConfig{}, fmt.Errorf("%w: port %v not supported", common.ErrPortNotSupported, port)
	}
}

func (t SmartLabelv1Decoder) Decode(ctx context.Context, data string, port uint8) (*decoder.DecodedUplink, error) {
	bytes, err := common.HexStringToBytes(data)
	if err != nil {
		return nil, err
	}

	switch port {
	case 192:
		uplink, err := t.solver.Solve(ctx, data)
		if err != nil {
			if t.fallbackSolver == nil {
				smartLabelDecoderSolverFailedCounter.Inc()
				return nil, common.WrapError(err, common.ErrSolverFailed)
			}

			uplink, err = t.fallbackSolver.Solve(ctx, data)
			if err != nil {
				smartLabelDecoderSolverFailedCounter.Inc()
				return nil, common.WrapError(err, common.ErrSolverFailed)
			}
			smartLabelDecoderSuccessfullyUsedFallbackSolverCounter.Inc()
		}

		return uplink, nil
	default:
		config, err := t.getConfig(port, bytes)
		if err != nil {
			return nil, err
		}

		if !t.skipValidation {
			err := common.ValidateLength(&data, &config)
			if err != nil {
				return nil, err
			}
		}

		decodedData, err := common.Decode(&data, &config)
		return decoder.NewDecodedUplink(config.Features, decodedData), err
	}
}

func battery(v any) any {
	return float32(common.BytesToUint16(v.([]byte))) / 1000
}

func photovoltaic(v any) any {
	return float32(common.BytesToUint16(v.([]byte))) / 1000
}

func temperature(v any) any {
	return float32(common.BytesToUint16(v.([]byte))) / 100
}

func humidity(v any) any {
	return float32(common.BytesToUint8(v.([]byte))) / 2
}

func moving(v any) any {
	return (v.([]byte))[0]&0x01 == 1
}

func latitude(v any) any {
	return float64(common.BytesToInt32(v.([]byte))) / 1000000
}

func longitude(v any) any {
	return float64(common.BytesToInt32(v.([]byte))) / 1000000
}

func altitude(v any) any {
	return float64(common.BytesToUint16(v.([]byte))) / 10
}

func timestamp(v any) any {
	return time.Unix(int64(common.BytesToUint32(v.([]byte))), 0).UTC()
}

func ttf(v any) any {
	return time.Duration(int64(common.BytesToUint8(v.([]byte)))) * time.Second
}

func pdop(v any) any {
	return float64(common.BytesToUint8(v.([]byte))) / 2
}

func alwaysTrue(v any) any {
	return true
}

func alwaysFalse(v any) any {
	return false
}

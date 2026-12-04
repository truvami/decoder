package tagxl

import (
	"reflect"

	"github.com/truvami/decoder/pkg/common"
	"github.com/truvami/decoder/pkg/decoder"
)

// +-----+------+------------------------------------------------+------------+
// | Tag | Size | Description                                    | Format     |
// +-----+------+------------------------------------------------+------------+
// | 40  | 1    | device flags                                   | byte       |
// |     |      | reserved                                       | uint4      |
// |     |      | accelerometer flag                             | uint1      |
// |     |      | wifi flag                                      | uint1      |
// |     |      | gnss flag                                      | uint1      |
// |     |      | firmware upgrade flag                          | uint1      |
// | 41  | 4    | moving interval                                | uint16, s  |
// |     |      | steady interval                                | uint16, s  |
// | 42  | 4    | accelerometer threshold                        | uint16, mg |
// |     |      | accelerometer delay                            | uint16, ms |
// | 43  | 1    | heartbeat interval                             | uint8, h   |
// | 44  | 1    | firmware upgrade advertisement                 | uint8, s   |
// | 45  | 2    | battery voltage                                | uint16, mv |
// | 46  | 4    | firmware hash                                  | byte[4]    |
// | 47  | 1    | rotation flags                                 | byte       |
// |     |      | reserved                                       | uint6      |
// |     |      | rotation invert                                | uint1      |
// |     |      | rotation confirmed                             | uint1      |
// | 49  | 2    | reset count since flash erase                  | uint16     |
// | 4a  | 4    | reset cause register value                     | uint32     |
// | 4b  | 4    | gnss scans since reset                         | uint16     |
// |     |      | wifi scans since reset                         | uint16     |
// | 4e  | 1    | Data rate setting (0-7)                        | uint8      |
// |     |      |   0: DR5 (EU868 SF7)                           |            |
// |     |      |   1: DR4 (EU868 SF8)                           |            |
// |     |      |   2: DR3 (EU868 SF9, US915 SF7)                |            |
// |     |      |   3: DR2 (EU868 SF10, US915 SF8)               |            |
// |     |      |   4: DR1 (EU868 SF11, US915 SF9)               |            |
// |     |      |   5: DR0 (EU868 SF12)                          |            |
// |     |      |   6: DR1-3 array (EU868 SF9-11, US915 SF7-9)   |            |
// |     |      |   7: ADR (SF7-12) for EU868                    |            |
// |     |      | See: https://docs.truvami.com/docs/Devices/tag%20XL%20/Payload%20Format%20%20tag%20XL/#settings-downlink
// | 63  | 2    | buffer level (heartbeat only)                  | uint16     |
// | b1  | 0-32 | lte apn                                        | ascii      |
// | b2  | 0-32 | lte api key (only reported as configured)      | ascii      |
// | b3  | 9    | lte upload time of day (after 00:00 UTC)       | uint16, min|
// |     |      | lte upload chunk size                          | uint16     |
// |     |      | lte connection timeout                         | uint16, s  |
// |     |      | lte upload back-off period                     | uint16, min|
// |     |      | lte upload retry count                         | uint8      |
// | d1  | 10   | gps scan duration                              | uint16, s  |
// |     |      | gps cool-off duration                          | uint16, s  |
// |     |      | gps hdop threshold (0 = disabled)              | uint16, x10|
// |     |      | gps vdop threshold (0 = disabled)              | uint16, x10|
// |     |      | gps pdop threshold (0 = disabled)              | uint16, x10|
// | d2  | 2-5  | gps constellation                              | uint8      |
// |     |      |   0: default (GPS+QZSS+SBAS+Galileo+BeiDou)    |            |
// |     |      |   1: GPS (+QZSS+SBAS)                          |            |
// |     |      |   2: GPS+Galileo                               |            |
// |     |      |   3: GPS+GLONASS                               |            |
// |     |      |   4: GPS+BeiDou                                |            |
// |     |      |   5: GPS+Galileo+BeiDou                        |            |
// |     |      |   6: GPS+Galileo+GLONASS                       |            |
// |     |      |   7: GPS+Galileo+GLONASS+BeiDou                |            |
// |     |      | gps power mode (0 = full power, 1 = low power) | uint8      |
// |     |      | gps dynamic model (u-blox CFG-NAVSPG-DYNMODEL) | uint8      |
// |     |      |   0: portable, 2: stationary, 3: pedestrian,   |            |
// |     |      |   4: automotive, 5: sea, 6-8: airborne <1/2/4g,|            |
// |     |      |   9: wrist, 10: bike                           |            |
// |     |      | gps static hold speed (0 = off)                | uint8, cm/s|
// |     |      | gps static hold exit distance                  | uint8, m   |
// |     |      | (older ts2 firmware sends only the first 2)    |            |
// +-----+------+------------------------------------------------+------------+

const (
	ConfigurationDownlinkPort uint8 = 151
	ConfigurationReportPort   uint8 = 151

	configurationEnvelopeMarker = 0x4c
	configurationMaxDataRate    = 7

	setterTagDeviceFlags           = 0x20
	setterTagMovingIntervals       = 0x21
	setterTagAccelerationThreshold = 0x22
	setterTagHeartbeatInterval     = 0x23
	setterTagAdvertisementInterval = 0x24
	setterTagRotationFlags         = 0x25
	setterTagDataRate              = 0x28

	actionTagAlarm        = 0x80
	actionTagResetDevice  = 0x81
	actionTagScanNow      = 0x82
	actionTagClearStorage = 0x83
	actionTagWipeAll      = 0x84

	tlvTagDeviceFlags           = 0x40
	tlvTagMovingIntervals       = 0x41
	tlvTagAccelerationThreshold = 0x42
	tlvTagHeartbeatInterval     = 0x43
	tlvTagAdvertisementInterval = 0x44
	tlvTagBattery               = 0x45
	tlvTagFirmwareHash          = 0x46
	tlvTagRotationFlags         = 0x47
	tlvTagResetCount            = 0x49
	tlvTagResetCause            = 0x4a
	tlvTagScanCounts            = 0x4b
	tlvTagDataRate              = 0x4e
	tlvTagBufferLevel           = 0x63
	tlvTagLteApn                = 0xb1
	tlvTagLteApiKey             = 0xb2
	tlvTagLteConnection         = 0xb3
	tlvTagGpsConfig             = 0xd1
	tlvTagGpsConstellation      = 0xd2
)

type setterSpec struct {
	tlvTag   byte
	valueLen int
}

var setterSpecs = map[byte]setterSpec{
	setterTagDeviceFlags:           {tlvTag: tlvTagDeviceFlags, valueLen: 1},
	setterTagMovingIntervals:       {tlvTag: tlvTagMovingIntervals, valueLen: 4},
	setterTagAccelerationThreshold: {tlvTag: tlvTagAccelerationThreshold, valueLen: 4},
	setterTagHeartbeatInterval:     {tlvTag: tlvTagHeartbeatInterval, valueLen: 1},
	setterTagAdvertisementInterval: {tlvTag: tlvTagAdvertisementInterval, valueLen: 1},
	setterTagRotationFlags:         {tlvTag: tlvTagRotationFlags, valueLen: 1},
	setterTagDataRate:              {tlvTag: tlvTagDataRate, valueLen: 1},
}

type Port151Payload struct {
	AccelerometerEnabled                 *bool             `json:"accelerometerEnabled"`
	WifiEnabled                          *bool             `json:"wifiEnabled"`
	GnssEnabled                          *bool             `json:"gnssEnabled"`
	FirmwareUpgrade                      *bool             `json:"firmwareUpgrade"`
	LocalizationIntervalWhileMoving      *uint16           `json:"movingInterval" validate:"gte=60,lte=86400"`
	LocalizationIntervalWhileSteady      *uint16           `json:"steadyInterval" validate:"gte=120,lte=86400"`
	AccelerometerWakeupThreshold         *uint16           `json:"accelerometerWakeupThreshold" validate:"gte=10,lte=8000"`
	AccelerometerDelay                   *uint16           `json:"accelerometerDelay" validate:"gte=1000,lte=10000"`
	HeartbeatInterval                    *uint8            `json:"heartbeatInterval" validate:"gte=0,lte=168"`
	AdvertisementFirmwareUpgradeInterval *uint8            `json:"advertisementFirmwareUpgradeInterval" validate:"gte=1,lte=86400"`
	Battery                              *float32          `json:"battery" validate:"gte=1,lte=5"`
	FirmwareHash                         *string           `json:"firmwareHash"`
	RotationInvert                       *bool             `json:"rotationInvert"`
	RotationConfirmed                    *bool             `json:"rotationConfirmed"`
	ResetCount                           *uint16           `json:"resetCount"`
	ResetCause                           *uint32           `json:"resetCause"`
	GnssScans                            *uint16           `json:"gnssScans"`
	WifiScans                            *uint16           `json:"wifiScans"`
	BufferLevel                          *uint16           `json:"bufferLevel"`
	DataRate                             *decoder.DataRate `json:"dataRate"`
	LteApn                               *string           `json:"lteApn"`
	LteApiKeyConfigured                  *bool             `json:"lteApiKeyConfigured"`
	LteUploadTimeOfDay                   *uint16           `json:"lteUploadTimeOfDay"`
	LteUploadChunkSize                   *uint16           `json:"lteUploadChunkSize"`
	LteConnectionTimeout                 *uint16           `json:"lteConnectionTimeout"`
	LteUploadBackoff                     *uint16           `json:"lteUploadBackoff"`
	LteUploadRetryCount                  *uint8            `json:"lteUploadRetryCount"`
	GpsScanDuration                      *uint16           `json:"gpsScanDuration"`
	GpsCooloffDuration                   *uint16           `json:"gpsCooloffDuration"`
	GpsHdopThreshold                     *float32          `json:"gpsHdopThreshold"`
	GpsVdopThreshold                     *float32          `json:"gpsVdopThreshold"`
	GpsPdopThreshold                     *float32          `json:"gpsPdopThreshold"`
	GpsConstellation                     *uint8            `json:"gpsConstellation"`
	GpsPowerMode                         *uint8            `json:"gpsPowerMode"`
	GpsDynamicModel                      *uint8            `json:"gpsDynamicModel"`
	GpsStaticHoldSpeed                   *uint8            `json:"gpsStaticHoldSpeed"`
	GpsStaticHoldDistance                *uint8            `json:"gpsStaticHoldDistance"`
}

var _ decoder.UplinkFeatureBattery = &Port151Payload{}
var _ decoder.UplinkFeatureConfig = &Port151Payload{}
var _ decoder.UplinkFeatureFirmwareVersion = &Port151Payload{}
var _ decoder.UplinkFeatureResetReason = &Port151Payload{}

func (p Port151Payload) GetBatteryVoltage() float64 {
	if p.Battery == nil {
		return 0
	}
	return float64(*p.Battery)
}

func (p Port151Payload) GetLowBattery() *bool {
	return nil
}

func (p Port151Payload) GetBle() *bool {
	return nil
}

func (p Port151Payload) GetGnss() *bool {
	return p.GnssEnabled
}

func (p Port151Payload) GetWifi() *bool {
	return p.WifiEnabled
}

func (p Port151Payload) GetAcceleration() *bool {
	return p.AccelerometerEnabled
}

func (p Port151Payload) GetMovingInterval() *uint32 {
	if p.LocalizationIntervalWhileMoving == nil {
		return nil
	}
	movingInterval := uint32(*p.LocalizationIntervalWhileMoving)
	return &movingInterval
}

func (p Port151Payload) GetSteadyInterval() *uint32 {
	if p.LocalizationIntervalWhileSteady == nil {
		return nil
	}
	steadyInterval := uint32(*p.LocalizationIntervalWhileSteady)
	return &steadyInterval
}

func (p Port151Payload) GetConfigInterval() *uint32 {
	if p.HeartbeatInterval == nil {
		return nil
	}
	interval := uint32(*p.HeartbeatInterval) * 60 * 60
	return &interval
}

func (p Port151Payload) GetGnssTimeout() *uint16 {
	return nil
}

func (p Port151Payload) GetAccelerometerThreshold() *uint16 {
	return p.AccelerometerWakeupThreshold
}

func (p Port151Payload) GetAccelerometerDelay() *uint16 {
	return p.AccelerometerDelay
}

func (p Port151Payload) GetBatteryInterval() *uint32 {
	return nil
}

func (p Port151Payload) GetRejoinInterval() *uint32 {
	return nil
}

func (p Port151Payload) GetLowLightThreshold() *uint16 {
	return nil
}

func (p Port151Payload) GetHighLightThreshold() *uint16 {
	return nil
}

func (p Port151Payload) GetLowTemperatureThreshold() *int8 {
	return nil
}

func (p Port151Payload) GetHighTemperatureThreshold() *int8 {
	return nil
}

func (p Port151Payload) GetAccessPointsThreshold() *uint8 {
	return nil
}

func (p Port151Payload) GetBatchSize() *uint16 {
	return nil
}

func (p Port151Payload) GetBufferSize() *uint16 {
	return nil
}

func (p Port151Payload) GetDataRate() *decoder.DataRate {
	return p.DataRate
}

func (p Port151Payload) GetFirmwareHash() *string {
	return p.FirmwareHash
}

func (p Port151Payload) GetFirmwareVersion() *string {
	return nil
}

// EFR32BG22 EMU_RSTCAUSE bit masks reported by the Tag XL firmware.
// See tag_xl/board/trackit/BSP/util/util.c::print_reset_cause and the
// EFR32xG22 reference manual. Bit 31 (VREGIN) is filtered out by the
// firmware before transmission; we mask defensively in case of replay.
const (
	tagXLResetCauseMask   uint32 = 0x7FFFFFFF
	tagXLResetCausePOR    uint32 = 0x00000001
	tagXLResetCausePIN    uint32 = 0x00000002
	tagXLResetCauseWDOG0  uint32 = 0x00000008
	tagXLResetCauseSYSREQ uint32 = 0x00000040
)

func (p Port151Payload) GetResetReason() decoder.ResetReason {
	if p.ResetCause == nil {
		return decoder.ResetReasonUnknown
	}

	cause := *p.ResetCause & tagXLResetCauseMask
	if cause == 0 {
		return decoder.ResetReasonUnknown
	}

	switch {
	case cause&tagXLResetCausePOR != 0:
		return decoder.ResetReasonPowerReset
	case cause&tagXLResetCausePIN != 0:
		return decoder.ResetReasonPinReset
	case cause&tagXLResetCauseWDOG0 != 0:
		return decoder.ResetReasonWatchdog
	case cause&tagXLResetCauseSYSREQ != 0:
		return decoder.ResetReasonSystemReset
	default:
		return decoder.ResetReasonOtherReset
	}
}

func port151PayloadConfig() common.PayloadConfig {
	return common.PayloadConfig{
		Tags: []common.TagConfig{
			{Name: "AccelerometerEnabled", Tag: tlvTagDeviceFlags, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return ((v.([]byte)[0] >> 3) & 0x01) != 0
			}},
			{Name: "WifiEnabled", Tag: tlvTagDeviceFlags, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return ((v.([]byte)[0] >> 2) & 0x01) != 0
			}},
			{Name: "GnssEnabled", Tag: tlvTagDeviceFlags, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return ((v.([]byte)[0] >> 1) & 0x01) != 0
			}},
			{Name: "FirmwareUpgrade", Tag: tlvTagDeviceFlags, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return (v.([]byte)[0] & 0x01) != 0
			}},
			{Name: "LocalizationIntervalWhileMoving", Tag: tlvTagMovingIntervals, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return uint16((common.BytesToUint32(v.([]byte)) >> 16) & 0xffff)
			}},
			{Name: "LocalizationIntervalWhileSteady", Tag: tlvTagMovingIntervals, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return uint16(common.BytesToUint32(v.([]byte)) & 0xffff)
			}},
			{Name: "AccelerometerWakeupThreshold", Tag: tlvTagAccelerationThreshold, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return uint16((common.BytesToUint32(v.([]byte)) >> 16) & 0xffff)
			}},
			{Name: "AccelerometerDelay", Tag: tlvTagAccelerationThreshold, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return uint16(common.BytesToUint32(v.([]byte)) & 0xffff)
			}},
			{Name: "HeartbeatInterval", Tag: tlvTagHeartbeatInterval, Optional: true},
			{Name: "AdvertisementFirmwareUpgradeInterval", Tag: tlvTagAdvertisementInterval, Optional: true},
			{Name: "Battery", Tag: tlvTagBattery, Optional: true, Feature: decoder.FeatureBattery, Transform: func(v any) any {
				return float32(common.BytesToUint16(v.([]byte))) / 1000
			}},
			{Name: "FirmwareHash", Tag: tlvTagFirmwareHash, Optional: true, Feature: decoder.FeatureFirmwareVersion, Hex: true},
			{Name: "RotationInvert", Tag: tlvTagRotationFlags, Optional: true, Transform: func(v any) any {
				return (v.([]byte)[0] & 0x01) != 0
			}},
			{Name: "RotationConfirmed", Tag: tlvTagRotationFlags, Optional: true, Transform: func(v any) any {
				return ((v.([]byte)[0] >> 1) & 0x01) != 0
			}},
			{Name: "ResetCount", Tag: tlvTagResetCount, Optional: true},
			{Name: "ResetCause", Tag: tlvTagResetCause, Optional: true, Feature: decoder.FeatureResetReason},
			{Name: "GnssScans", Tag: tlvTagScanCounts, Optional: true, Transform: func(v any) any {
				return uint16((common.BytesToUint32(v.([]byte)) >> 16) & 0xffff)
			}},
			{Name: "WifiScans", Tag: tlvTagScanCounts, Optional: true, Transform: func(v any) any {
				return uint16(common.BytesToUint32(v.([]byte)) & 0xffff)
			}},
			// heartbeat telemetry, not tied to a buffered position uplink, so no FeatureBuffered
			{Name: "BufferLevel", Tag: tlvTagBufferLevel, Optional: true, Transform: uint16At(0)},
			{Name: "DataRate", Tag: tlvTagDataRate, Optional: true, Transform: func(v any) any {
				if b, ok := v.([]byte); ok && len(b) > 0 {
					return DataRateFromUint8(b[0])
				}
				return nil
			}},
			{Name: "LteApn", Tag: tlvTagLteApn, Optional: true, Feature: decoder.FeatureConfig},
			// never expose the api key itself, only whether one is configured
			{Name: "LteApiKeyConfigured", Tag: tlvTagLteApiKey, Optional: true, Feature: decoder.FeatureConfig, Transform: func(v any) any {
				return len(v.([]byte)) > 0
			}},
			{Name: "LteUploadTimeOfDay", Tag: tlvTagLteConnection, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(0)},
			{Name: "LteUploadChunkSize", Tag: tlvTagLteConnection, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(2)},
			{Name: "LteConnectionTimeout", Tag: tlvTagLteConnection, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(4)},
			{Name: "LteUploadBackoff", Tag: tlvTagLteConnection, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(6)},
			{Name: "LteUploadRetryCount", Tag: tlvTagLteConnection, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(8)},
			{Name: "GpsScanDuration", Tag: tlvTagGpsConfig, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(0)},
			{Name: "GpsCooloffDuration", Tag: tlvTagGpsConfig, Optional: true, Feature: decoder.FeatureConfig, Transform: uint16At(2)},
			{Name: "GpsHdopThreshold", Tag: tlvTagGpsConfig, Optional: true, Feature: decoder.FeatureConfig, Transform: dopAt(4)},
			{Name: "GpsVdopThreshold", Tag: tlvTagGpsConfig, Optional: true, Feature: decoder.FeatureConfig, Transform: dopAt(6)},
			{Name: "GpsPdopThreshold", Tag: tlvTagGpsConfig, Optional: true, Feature: decoder.FeatureConfig, Transform: dopAt(8)},
			{Name: "GpsConstellation", Tag: tlvTagGpsConstellation, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(0)},
			{Name: "GpsPowerMode", Tag: tlvTagGpsConstellation, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(1)},
			{Name: "GpsDynamicModel", Tag: tlvTagGpsConstellation, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(2)},
			{Name: "GpsStaticHoldSpeed", Tag: tlvTagGpsConstellation, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(3)},
			{Name: "GpsStaticHoldDistance", Tag: tlvTagGpsConstellation, Optional: true, Feature: decoder.FeatureConfig, Transform: uint8At(4)},
		},
		TargetType: reflect.TypeOf(Port151Payload{}),
		Features:   []decoder.Feature{decoder.FeatureDataRate},
	}
}

// uint16At returns the big-endian uint16 at offset, or nil when the value is too short.
func uint16At(offset int) func(v any) any {
	return func(v any) any {
		b := v.([]byte)
		if len(b) < offset+2 {
			return nil
		}
		return common.BytesToUint16(b[offset : offset+2])
	}
}

// uint8At returns the byte at offset, or nil when the value is too short.
func uint8At(offset int) func(v any) any {
	return func(v any) any {
		b := v.([]byte)
		if len(b) < offset+1 {
			return nil
		}
		return b[offset]
	}
}

// dopAt returns the DOP threshold (transmitted as DOP x10) at offset.
func dopAt(offset int) func(v any) any {
	return func(v any) any {
		value := uint16At(offset)(v)
		if value == nil {
			return nil
		}
		return float32(value.(uint16)) / 10
	}
}

// DataRateFromUint8 converts a uint8 data rate value to the corresponding TagXL DataRate enum.
func DataRateFromUint8(value uint8) decoder.DataRate {
	switch value {
	case 0:
		return decoder.DataRateTagXLDR5
	case 1:
		return decoder.DataRateTagXLDR4
	case 2:
		return decoder.DataRateTagXLDR3
	case 3:
		return decoder.DataRateTagXLDR2
	case 4:
		return decoder.DataRateTagXLDR1
	case 5:
		return decoder.DataRateTagXLDR0
	case 6:
		return decoder.DataRateTagXLDR1To3
	case 7:
		return decoder.DataRateTagXLADR
	default:
		return decoder.DataRateUnknown
	}
}

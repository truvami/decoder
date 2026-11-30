package smartlabel

import (
	"fmt"
	"reflect"
	"time"

	"github.com/truvami/decoder/pkg/common"
	"github.com/truvami/decoder/pkg/decoder"
)

// listen... I know what it looks like, but I am not
// changing the whole codebase structure for one port,
// we can do that for the new decoder version, so hold
// your horses, okey? I can hear you gasping from a far

type Port164Payload struct {
	Timestamp time.Time
	Reason    uint8
	Cut       int8
	Rssi1     int8
	Mac1      string
	Rssi2     *int8
	Mac2      *string
	Rssi3     *int8
	Mac3      *string
	Rssi4     *int8
	Mac4      *string
	Rssi5     *int8
	Mac5      *string
	Rssi6     *int8
	Mac6      *string
	Rssi7     *int8
	Mac7      *string
	Rssi8     *int8
	Mac8      *string
	Rssi9     *int8
	Mac9      *string
	Rssi10    *int8
	Mac10     *string
	Rssi11    *int8
	Mac11     *string
	Rssi12    *int8
	Mac12     *string
	Rssi13    *int8
	Mac13     *string
	Rssi14    *int8
	Mac14     *string
	Rssi15    *int8
	Mac15     *string
	Rssi16    *int8
	Mac16     *string
	Rssi17    *int8
	Mac17     *string
	Rssi18    *int8
	Mac18     *string
	Rssi19    *int8
	Mac19     *string
	Rssi20    *int8
	Mac20     *string
	Rssi21    *int8
	Mac21     *string
	Rssi22    *int8
	Mac22     *string
	Rssi23    *int8
	Mac23     *string
	Rssi24    *int8
	Mac24     *string
	Rssi25    *int8
	Mac25     *string
	Rssi26    *int8
	Mac26     *string
	Rssi27    *int8
	Mac27     *string
	Rssi28    *int8
	Mac28     *string
	Rssi29    *int8
	Mac29     *string
	Rssi30    *int8
	Mac30     *string
	Rssi31    *int8
	Mac31     *string
	Rssi32    *int8
	Mac32     *string
	Rssi33    *int8
	Mac33     *string
	Rssi34    *int8
	Mac34     *string
	Rssi35    *int8
	Mac35     *string
	Rssi36    *int8
	Mac36     *string
	Rssi37    *int8
	Mac37     *string
	Rssi38    *int8
	Mac38     *string
	Rssi39    *int8
	Mac39     *string
	Rssi40    *int8
	Mac40     *string
	Rssi41    *int8
	Mac41     *string
	Rssi42    *int8
	Mac42     *string
	Rssi43    *int8
	Mac43     *string
	Rssi44    *int8
	Mac44     *string
	Rssi45    *int8
	Mac45     *string
	Rssi46    *int8
	Mac46     *string
	Rssi47    *int8
	Mac47     *string
	Rssi48    *int8
	Mac48     *string
	Rssi49    *int8
	Mac49     *string
	Rssi50    *int8
	Mac50     *string
	Rssi51    *int8
	Mac51     *string
	Rssi52    *int8
	Mac52     *string
	Rssi53    *int8
	Mac53     *string
	Rssi54    *int8
	Mac54     *string
	Rssi55    *int8
	Mac55     *string
	Rssi56    *int8
	Mac56     *string
	Rssi57    *int8
	Mac57     *string
	Rssi58    *int8
	Mac58     *string
	Rssi59    *int8
	Mac59     *string
	Rssi60    *int8
	Mac60     *string
	Rssi61    *int8
	Mac61     *string
	Rssi62    *int8
	Mac62     *string
	Rssi63    *int8
	Mac63     *string
	Rssi64    *int8
	Mac64     *string
}

func abs8(v int8) uint8 {
	if v < 0 {
		return uint8(-v)
	}
	return uint8(v)
}

func port164PayloadConfig(payload []byte) (common.PayloadConfig, error) {
	port164HeaderLen := uint8(13)
	port164MaxBles := uint8(64)

	if uint8(len(payload)) < port164HeaderLen {
		return common.PayloadConfig{}, common.ErrPayloadTooShort
	}

	cut := int8(payload[5])
	if cut < -5 || cut > 5 {
		return common.PayloadConfig{}, fmt.Errorf("invalid ble mac cut: %d", cut)
	}

	addressLen := 6 - abs8(cut)
	recordLen := addressLen + 1

	remainingLen := uint8(len(payload)) - port164HeaderLen
	if remainingLen%recordLen != 0 {
		return common.PayloadConfig{}, fmt.Errorf(
			"port 164 invalid payload length %d for cut %d with %d trailing bytes",
			len(payload), cut, remainingLen%recordLen,
		)
	}

	macs := 1 + remainingLen/recordLen
	if macs > port164MaxBles {
		return common.PayloadConfig{}, fmt.Errorf(
			"port 164 contains %d ble macs while decoder supports at most %d",
			macs, port164MaxBles,
		)
	}

	fields := []common.FieldConfig{
		{Name: "Timestamp", Start: 0, Length: 4, Transform: timestamp},
		{Name: "Reason", Start: 4, Length: 1},
		{Name: "Cut", Start: 5, Length: 1},
		{Name: "Rssi1", Start: 6, Length: 1},
		{Name: "Mac1", Start: 7, Length: 6, Hex: true},
	}

	for i := uint8(2); i <= macs; i++ {
		start := port164HeaderLen + (i-2)*recordLen

		fields = append(fields,
			common.FieldConfig{Name: fmt.Sprintf("Rssi%d", i), Start: int(start), Length: 1},
			common.FieldConfig{Name: fmt.Sprintf("Mac%d", i), Start: int(start + 1), Length: int(addressLen), Hex: true},
		)
	}

	features := []decoder.Feature{decoder.FeatureTimestamp, decoder.FeatureBle}

	if payload[4] == 1 || payload[4] == 2 {
		features = append(features, decoder.FeatureMoving)
	}

	return common.PayloadConfig{
		Fields:     fields,
		TargetType: reflect.TypeOf(Port164Payload{}),
		Features:   features,
	}, nil
}

var _ decoder.UplinkFeatureTimestamp = &Port164Payload{}
var _ decoder.UplinkFeatureMoving = &Port164Payload{}
var _ decoder.UplinkFeatureBle = &Port164Payload{}

func (p Port164Payload) GetTimestamp() *time.Time {
	return &p.Timestamp
}

func (p Port164Payload) IsMoving() bool {
	return p.Reason == 2
}

func appendBeacon(beacons []decoder.Beacon, mac string, cut int8, part *string, rssi *int8) []decoder.Beacon {
	if part == nil {
		return beacons
	}

	full := ""

	if cut >= 0 {
		full = mac[:int(cut)*2] + *part
	} else {
		full = *part + mac[len(*part):]
	}

	return append(beacons, decoder.Beacon{
		MAC:  full,
		RSSI: rssi,
	})
}

func (p Port164Payload) GetBeacons() []decoder.Beacon {
	beacons := []decoder.Beacon{}

	if p.Mac1 != "" {
		beacons = append(beacons, decoder.Beacon{
			MAC:  p.Mac1,
			RSSI: &p.Rssi1,
		})
	}

	value := reflect.ValueOf(p)
	for i := 2; ; i++ {
		macField := value.FieldByName(fmt.Sprintf("Mac%d", i))
		rssiField := value.FieldByName(fmt.Sprintf("Rssi%d", i))

		if !macField.IsValid() || !rssiField.IsValid() {
			break
		}

		if macField.IsNil() {
			continue
		}

		part, ok := macField.Interface().(*string)
		if !ok {
			continue
		}

		rssi, ok := rssiField.Interface().(*int8)
		if !ok {
			continue
		}

		beacons = appendBeacon(beacons, p.Mac1, p.Cut, part, rssi)
	}

	return beacons
}

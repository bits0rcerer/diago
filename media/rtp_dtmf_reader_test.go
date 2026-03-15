package media

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestDtmfEvent struct {
	DTMFEvent
	timestamp uint32
}

func testDTMFLoopSequence(r *RTPDtmfReader, sequence []TestDtmfEvent) string {
	detected := strings.Builder{}
	for i, ev := range sequence {
		fmt.Println("Processing", ev, i)
		r.processDTMFEvent(ev.DTMFEvent, ev.timestamp)
		dtmf, set := r.ReadDTMF()
		if set {
			detected.WriteRune(dtmf)
		}
	}
	return detected.String()
}

func TestDTMFReader(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 109
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 640}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 0, EndOfEvent: false, Volume: 10, Duration: 160}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: false, Volume: 10, Duration: 320}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: false, Volume: 10, Duration: 480}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: false, Volume: 10, Duration: 640}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 0, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 9, EndOfEvent: false, Volume: 10, Duration: 160}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: false, Volume: 10, Duration: 320}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: false, Volume: 10, Duration: 480}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: false, Volume: 10, Duration: 640}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
		{DTMFEvent{Event: 9, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "109", dtmf)
}

func TestDTMFReaderRepeated(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 111
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 640}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 640}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 640}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 3},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "111", dtmf)
}

func TestDTMFReaderLatePacket(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 1
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1}, // End event received before
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 640}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 10, Duration: 800}, 1},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "1", dtmf)
}

func TestDTMFReaderLostEndPacket(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 12
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 160}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 320}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 10, Duration: 480}, 1},

		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 10, Duration: 160}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 10, Duration: 320}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 10, Duration: 480}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: true, Volume: 10, Duration: 800}, 2},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "12", dtmf)
}

func TestDTMFReaderOnlyEndPacket(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 123
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 2, EndOfEvent: true, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 3, EndOfEvent: true, Volume: 0, Duration: 800}, 3},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "123", dtmf)
}

func TestDTMFReaderAVM_Fritzbox(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 1
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "1", dtmf)
}

func TestDTMFReaderAVM_FritzboxRepeated(t *testing.T) {
	r := RTPDtmfReader{}

	// DTMF 123
	sequence := []TestDtmfEvent{
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 0}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: false, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 1, EndOfEvent: true, Volume: 0, Duration: 800}, 1},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 0, Duration: 0}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 0, Duration: 0}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 0, Duration: 0}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: false, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: true, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: true, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 2, EndOfEvent: true, Volume: 0, Duration: 800}, 2},
		{DTMFEvent{Event: 3, EndOfEvent: false, Volume: 0, Duration: 0}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: false, Volume: 0, Duration: 0}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: false, Volume: 0, Duration: 0}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: false, Volume: 0, Duration: 800}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: false, Volume: 0, Duration: 800}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: true, Volume: 0, Duration: 800}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: true, Volume: 0, Duration: 800}, 3},
		{DTMFEvent{Event: 3, EndOfEvent: true, Volume: 0, Duration: 800}, 3},
	}

	dtmf := testDTMFLoopSequence(&r, sequence)
	assert.Equal(t, "123", dtmf)
}

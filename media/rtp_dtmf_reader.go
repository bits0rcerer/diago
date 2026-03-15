// SPDX-License-Identifier: MPL-2.0
// SPDX-FileCopyrightText: Copyright (c) 2024, Emir Aganovic

package media

import (
	"container/list"
	"context"
	"io"
	"log/slog"
)

type RTPDtmfReader struct {
	codec        Codec // Depends on media session. Defaults to 101 per current mapping
	reader       io.Reader
	packetReader *RTPPacketReader

	dtmfEvents          list.List
	latestDtmfTimestamp uint32
	currentEvent        *DTMFEvent
}

// RTP DTMF writer is midleware for reading DTMF events
// It reads from io Reader and checks packet Reader
func NewRTPDTMFReader(codec Codec, packetReader *RTPPacketReader, reader io.Reader) *RTPDtmfReader {
	return &RTPDtmfReader{
		codec:        codec,
		packetReader: packetReader,
		reader:       reader,
		// dmtfs:        make([]rune, 0, 5), // have some
	}
}

// Write is RTP io.Writer which adds more sync mechanism
func (w *RTPDtmfReader) Read(b []byte) (int, error) {
	n, err := w.reader.Read(b)
	if err != nil {
		// Signal our reader that no more dtmfs will be read
		// close(w.dtmfCh)
		return n, err
	}

	// Check is this DTMF
	hdr := w.packetReader.PacketHeader
	if hdr.PayloadType != w.codec.PayloadType {
		return n, nil
	}

	// Now decode DTMF
	ev := DTMFEvent{}
	if err := DTMFDecode(b, &ev); err != nil {
		slog.Error("Failed to decode DTMF event", "error", err)
	}
	w.processDTMFEvent(ev, hdr.Timestamp)
	return n, nil
}

func (w *RTPDtmfReader) processDTMFEvent(ev DTMFEvent, timestamp uint32) {
	if DefaultLogger().Handler().Enabled(context.Background(), slog.LevelDebug) {
		// Expensive call on logger
		DefaultLogger().Debug("Processing DTMF event", "ev", ev, "timestamp", timestamp)
	}

	_, ok := dtmfEventMappingRev[ev.Event]
	if !ok {
		// Not a dtmf event
		return
	}

	// Only inspect event packets for the latest and ongoing event
	if timestamp < w.latestDtmfTimestamp {
		return
	}
	w.latestDtmfTimestamp = timestamp

	if w.currentEvent != nil {
		// We have an ongoing event
		if w.currentEvent.Event != ev.Event {
			// Ongoing event implicitly ended by new event
			w.dtmfEvents.PushBack(dtmfEventMappingRev[w.currentEvent.Event])
			w.currentEvent = nil
		} else {
			// Update for the ongoing event

			if ev.Duration < w.currentEvent.Duration {
				// Received invalid or out of order packet
				return
			}

			*w.currentEvent = ev
		}
	} else {
		// store current event
		w.currentEvent = new(DTMFEvent)
		*w.currentEvent = ev
	}

	if ev.EndOfEvent {
		// Received an event end

		if ev.Duration == 0 {
			// Invalid event
			return
		}

		w.dtmfEvents.PushBack(dtmfEventMappingRev[ev.Event])
		w.currentEvent = nil

		// We can assume that the next timestamp has to be at least current timestamp + 1
		// This way we can filter out retransmissions of the end packet
		w.latestDtmfTimestamp += 1
	}
}

func (w *RTPDtmfReader) ReadDTMF() (rune, bool) {
	if front := w.dtmfEvents.Front(); front != nil {
		w.dtmfEvents.Remove(front)
		return front.Value.(rune), true
	}
	return 0, false
}

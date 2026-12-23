package main

import (
	"testing"
	"time"
)

func TestSkipToneOnlyTranscription(t *testing.T) {
	tg := &Talkgroup{TranscribeOnToneOnly: true}
	call := &Call{Talkgroup: tg}
	if !skipToneOnlyTranscription(call) {
		t.Fatal("no tones should skip")
	}
	call.HasTones = true
	if skipToneOnlyTranscription(call) {
		t.Fatal("HasTones should transcribe")
	}
	call.HasTones = false
	call.ToneSequence = &ToneSequence{MatchedToneSets: []*ToneSet{{Id: "a"}}}
	if skipToneOnlyTranscription(call) {
		t.Fatal("matched tone set should transcribe")
	}
	call.Talkgroup.TranscribeOnToneOnly = false
	call.ToneSequence = nil
	if skipToneOnlyTranscription(call) {
		t.Fatal("flag off should never skip")
	}
}

func TestAwaitingVoiceForTones(t *testing.T) {
	now := time.Now()
	call := &Call{System: &System{Id: 2}, Talkgroup: &Talkgroup{Id: 27}, Timestamp: now}
	controller := &Controller{pendingTones: map[string]*PendingToneSequence{}}
	if controller.awaitingVoiceForTones(call) {
		t.Fatal("nothing pending should not wait")
	}
	pending := &PendingToneSequence{Timestamp: now.Add(-20 * time.Second).UnixMilli()}
	controller.pendingTones["2:27"] = pending
	if !controller.awaitingVoiceForTones(call) {
		t.Fatal("recent pending tones should wait")
	}
	pending.Timestamp = now.Add(time.Second).UnixMilli()
	if controller.awaitingVoiceForTones(call) {
		t.Fatal("call older than the tones should not wait")
	}
	pending.Timestamp = now.Add(-3 * time.Minute).UnixMilli()
	if controller.awaitingVoiceForTones(call) {
		t.Fatal("expired pending tones should not wait")
	}
}

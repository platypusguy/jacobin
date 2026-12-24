/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaTime

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
	"time"
)

func initInstantSourceTestEnvironment() {
	initClockTestEnvironment()
	Load_Time_InstantSource()
}

func TestInstantSource_System(t *testing.T) {
	initInstantSourceTestEnvironment()

	s1 := instantSourceSystem(nil).(*object.Object)
	s2 := instantSourceSystem(nil).(*object.Object)
	if s1 == nil || s1 != s2 {
		t.Fatalf("InstantSource.system() should return non-nil singleton")
	}
	if cn := object.GoStringFromStringPoolIndex(s1.KlassName); cn != classNameSystemInstantSourceVal {
		t.Fatalf("expected %s, got %s", classNameSystemInstantSourceVal, cn)
	}

	// toString / equals / hashCode
	if got := object.GoStringFromStringObject(systemInstantSourceToString([]any{s1}).(*object.Object)); got != "SystemInstantSource" {
		t.Errorf("expected SystemInstantSource, got %s", got)
	}
	if systemInstantSourceEquals([]any{s1, s2}) != types.JavaBoolTrue {
		t.Errorf("expected SystemInstantSource equal to itself")
	}
	if systemInstantSourceHashCode([]any{s1}) != systemInstantSourceHashCode([]any{s2}) {
		t.Errorf("expected consistent hashCode")
	}

	// millis & instant
	m := instantSourceMillis([]any{s1}).(int64)
	nowMilli := time.Now().UnixMilli()
	if m < nowMilli-2000 || m > nowMilli+2000 {
		t.Errorf("millis out of range: got %d, expected near %d", m, nowMilli)
	}
	inst := instantSourceInstant([]any{s1}).(*object.Object)
	nowSec := time.Now().Unix()
	sec := getInstantEpochSecondVal(inst)
	if sec < nowSec-2 || sec > nowSec+2 {
		t.Errorf("instant epochSecond out of range: got %d, expected near %d", sec, nowSec)
	}

	// withZone returns SystemClock with requested zone
	paris := makeZoneIdFromID("Europe/Paris")
	clk := instantSourceWithZone([]any{s1, paris}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(clk.KlassName); cn != classNameSystemClockVal {
		t.Fatalf("expected %s from system().withZone(), got %s", classNameSystemClockVal, cn)
	}
	if getZoneIdString(clockGetZone([]any{clk}).(*object.Object)) != "Europe/Paris" {
		t.Errorf("expected Europe/Paris zone")
	}

	// withZone(null) -> NPE
	if geb, ok := instantSourceWithZone([]any{s1, nil}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for withZone(null), got %v", geb)
	}
	if geb, ok := systemInstantSourceWithZone([]any{s1, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for systemInstantSourceWithZone(null), got %v", geb)
	}
}

func TestInstantSource_Fixed_Offset_Tick(t *testing.T) {
	initInstantSourceTestEnvironment()

	inst := createInstant(1000, 500000000) // 1000.5s
	fixed := instantSourceFixed([]any{inst}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(fixed.KlassName); cn != classNameFixedClockVal {
		t.Fatalf("expected FixedClock, got %s", cn)
	}
	if getZoneIdString(clockGetZone([]any{fixed}).(*object.Object)) != "Z" {
		t.Errorf("expected ZoneOffset.UTC (Z), got %s", getZoneIdString(clockGetZone([]any{fixed}).(*object.Object)))
	}
	if m := instantSourceMillis([]any{fixed}).(int64); m != 1000500 {
		t.Errorf("expected millis 1000500, got %d", m)
	}
	gotInst := instantSourceInstant([]any{fixed}).(*object.Object)
	if getInstantEpochSecondVal(gotInst) != 1000 || getInstantNanoVal(gotInst) != 500000000 {
		t.Errorf("fixed instant mismatch: %d.%d", getInstantEpochSecondVal(gotInst), getInstantNanoVal(gotInst))
	}

	// offset(fixed, +10s)
	off := instantSourceOffset([]any{fixed, createDuration(10, 0)}).(*object.Object)
	offInst := instantSourceInstant([]any{off}).(*object.Object)
	if getInstantEpochSecondVal(offInst) != 1010 || getInstantNanoVal(offInst) != 500000000 {
		t.Errorf("offset instant mismatch: %d.%d", getInstantEpochSecondVal(offInst), getInstantNanoVal(offInst))
	}
	if m := instantSourceMillis([]any{off}).(int64); m != 1010500 {
		t.Errorf("offset millis expected 1010500, got %d", m)
	}

	// offset(fixed, -5s)
	negOff := instantSourceOffset([]any{fixed, createDuration(-5, 0)}).(*object.Object)
	if m := instantSourceMillis([]any{negOff}).(int64); m != 995500 {
		t.Errorf("negative offset millis expected 995500, got %d", m)
	}

	// tick(fixed, 1s) truncates 1000.5s -> 1000.0s
	tk := instantSourceTick([]any{fixed, createDuration(1, 0)}).(*object.Object)
	tkInst := instantSourceInstant([]any{tk}).(*object.Object)
	if getInstantEpochSecondVal(tkInst) != 1000 || getInstantNanoVal(tkInst) != 0 {
		t.Errorf("tick(1s) instant expected 1000.0, got %d.%d", getInstantEpochSecondVal(tkInst), getInstantNanoVal(tkInst))
	}

	// offset/tick on InstantSource.system()
	sys := instantSourceSystem(nil).(*object.Object)
	sysOff := instantSourceOffset([]any{sys, createDuration(60, 0)}).(*object.Object)
	if sec := getInstantEpochSecondVal(instantSourceInstant([]any{sysOff}).(*object.Object)); sec < time.Now().Unix()+58 {
		t.Errorf("system offset(+60s) too small: %d", sec)
	}
	sysTk := instantSourceTick([]any{sys, createDuration(1, 0)}).(*object.Object)
	if nano := getInstantNanoVal(instantSourceInstant([]any{sysTk}).(*object.Object)); nano != 0 {
		t.Errorf("system tick(1s) expected 0 nanos, got %d", nano)
	}

	// Null & invalid argument errors
	for _, bad := range []any{
		instantSourceFixed([]any{nil}),
		instantSourceFixed([]any{object.Null}),
		instantSourceOffset([]any{nil, createDuration(1, 0)}),
		instantSourceOffset([]any{fixed, nil}),
		instantSourceTick([]any{nil, createDuration(1, 0)}),
		instantSourceTick([]any{fixed, nil}),
		instantSourceInstant([]any{object.Null}),
		instantSourceMillis([]any{object.Null}),
	} {
		if geb, ok := bad.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
			t.Errorf("expected NullPointerException, got %v", bad)
		}
	}
	if geb, ok := instantSourceTick([]any{fixed, createDuration(-1, 0)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative tick duration, got %v", geb)
	}
}

func TestInstantSource_SourceClock(t *testing.T) {
	initInstantSourceTestEnvironment()

	fixed := instantSourceFixed([]any{createInstant(500, 250000000)}).(*object.Object)
	tokyo := makeZoneIdFromID("Asia/Tokyo")
	paris := makeZoneIdFromID("Europe/Paris")

	// Construct Clock$SourceClock directly via <init>
	sc := object.MakeEmptyObjectWithClassName(&classNameSourceClockVal)
	if ret := sourceClockInit([]any{sc, fixed, tokyo}); ret != nil {
		t.Fatalf("sourceClockInit returned error: %v", ret)
	}
	if getZoneIdString(clockGetZone([]any{sc}).(*object.Object)) != "Asia/Tokyo" {
		t.Errorf("expected Asia/Tokyo zone")
	}
	if m := clockMillis([]any{sc}).(int64); m != 500250 {
		t.Errorf("SourceClock millis expected 500250, got %d", m)
	}
	scInst := clockInstant([]any{sc}).(*object.Object)
	if getInstantEpochSecondVal(scInst) != 500 || getInstantNanoVal(scInst) != 250000000 {
		t.Errorf("SourceClock instant mismatch: %d.%d", getInstantEpochSecondVal(scInst), getInstantNanoVal(scInst))
	}

	// withZone on SourceClock
	if clockWithZone([]any{sc, tokyo}).(*object.Object) != sc {
		t.Errorf("withZone with same zone should return self")
	}
	scParis := clockWithZone([]any{sc, paris}).(*object.Object)
	if getZoneIdString(clockGetZone([]any{scParis}).(*object.Object)) != "Europe/Paris" {
		t.Errorf("expected Europe/Paris zone after withZone")
	}

	// equals, hashCode, toString
	sc2 := createSourceClock(fixed, tokyo)
	if clockEquals([]any{sc, sc2}) != types.JavaBoolTrue {
		t.Errorf("expected equal SourceClocks")
	}
	if clockHashCode([]any{sc}) != clockHashCode([]any{sc2}) {
		t.Errorf("expected equal hashCodes")
	}
	str := object.GoStringFromStringObject(clockToString([]any{sc}).(*object.Object))
	if len(str) < 12 || str[:12] != "SourceClock[" {
		t.Errorf("unexpected SourceClock toString: %s", str)
	}

	// Compose SourceClock with OffsetClock
	scOff := clockOffset([]any{sc, createDuration(10, 0)}).(*object.Object)
	if m := clockMillis([]any{scOff}).(int64); m != 510250 {
		t.Errorf("OffsetClock(SourceClock) millis expected 510250, got %d", m)
	}

	// Custom non-Clock InstantSource wrapped via InstantSource.withZone
	customCls := "test/CustomInstantSource"
	customObj := object.MakeEmptyObjectWithClassName(&customCls)
	wrapped := instantSourceWithZone([]any{customObj, paris}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(wrapped.KlassName); cn != classNameSourceClockVal {
		t.Fatalf("expected SourceClock for custom InstantSource.withZone, got %s", cn)
	}
	if getZoneIdString(clockGetZone([]any{wrapped}).(*object.Object)) != "Europe/Paris" {
		t.Errorf("expected Europe/Paris on wrapped SourceClock")
	}
}

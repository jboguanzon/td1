package main

import (
	"fmt"
	"time"
)

type timerManager struct {
	timers []*timer
}

func newTimerManager() *timerManager {
	return &timerManager{
		timers: []*timer{},
	}
}

func (tm *timerManager) addTimer(duration time.Duration, repeat bool, autostart bool, callbackFunc func()) {
	tm.timers = append(tm.timers, newTimer(duration, repeat, autostart, callbackFunc))
}

func (tm *timerManager) updateTimers() {
	for _, timer := range tm.timers {
		timer.update()
	}
}

type timer struct {
	duration     time.Duration
	startTime    time.Time
	active       bool
	repeat       bool
	callbackFunc func()
}

func newTimer(duration time.Duration, repeat bool, autostart bool, callbackFunc func()) *timer {
	timer := &timer{
		duration:     duration,
		active:       false,
		repeat:       repeat,
		callbackFunc: callbackFunc,
	}

	fmt.Printf("startTime: %s", timer.startTime)

	if autostart {
		timer.activate()
	}

	return timer
}

func (t *timer) activate() {
	t.active = true
	t.startTime = time.Now()
}

func (t *timer) deactivate() {
	t.active = false
	if t.repeat {
		t.activate()
	}
}

func (t *timer) update() {
	if !t.active {
		return
	}

	if time.Since(t.startTime) > t.duration {
		t.callbackFunc()
		t.deactivate()
	}
}

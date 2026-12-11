package main

import "testing"

func TestLifecycleServiceInitialState(t *testing.T) {
	service := &LifecycleService{}

	if service.canExit() {
		t.Fatal("exit should not initially be authorized")
	}
}

func TestLifecycleServiceUninitialized(t *testing.T) {
	service := &LifecycleService{}

	if err := service.RequestExit(); err == nil {
		t.Fatal("expected uninitialized application error")
	}

	if service.canExit() {
		t.Fatal("failed request authorized exit")
	}
}

func TestLifecycleServiceAuthorization(t *testing.T) {
	service := &LifecycleService{}

	service.exitAuthorized.Store(true)

	if !service.canExit() {
		t.Fatal("expected authorized exit")
	}
}

func TestLifecycleServiceNotifyUninitialized(t *testing.T) {
	service := &LifecycleService{}

	// Must not panic without an application.
	service.notifyExitRequested()
}

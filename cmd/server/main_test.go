package main

import "testing"

func TestDeploymentURL(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://support.example.test/")
	got, err := deploymentURL("8080")
	if err != nil {
		t.Fatalf("deploymentURL() error = %v", err)
	}
	if got != "https://support.example.test" {
		t.Fatalf("deploymentURL() = %q", got)
	}
}

func TestDeploymentURLRejectsPath(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://support.example.test/app")
	if _, err := deploymentURL("8080"); err == nil {
		t.Fatal("deploymentURL() accepted an origin with a path")
	}
}

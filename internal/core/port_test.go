package core

import "testing"

func TestFindCloseTargetRequiresSelectedPIDAndProtocol(t *testing.T) {
	lines := []string{
		"TCP    127.0.0.1:8080    0.0.0.0:0    LISTENING    1111",
		"TCP    0.0.0.0:8080      0.0.0.0:0    LISTENING    2222",
	}

	pid, ok := findCloseTarget(lines, PortInfo{Port: 8080, PID: 2222, Protocol: "TCP"})
	if !ok {
		t.Fatal("expected selected TCP listener to be found")
	}
	if pid != "2222" {
		t.Fatalf("expected PID 2222, got %q", pid)
	}
}

func TestFindCloseTargetSupportsUDPSelectedRow(t *testing.T) {
	lines := []string{
		"UDP    0.0.0.0:5353       *:*                                    3333",
	}

	pid, ok := findCloseTarget(lines, PortInfo{Port: 5353, PID: 3333, Protocol: "UDP"})
	if !ok {
		t.Fatal("expected selected UDP binding to be found")
	}
	if pid != "3333" {
		t.Fatalf("expected PID 3333, got %q", pid)
	}
}

func TestFindCloseTargetDoesNotCloseDifferentProtocol(t *testing.T) {
	lines := []string{
		"TCP    0.0.0.0:5353       0.0.0.0:0    LISTENING    4444",
		"UDP    0.0.0.0:5353       *:*                                    3333",
	}

	pid, ok := findCloseTarget(lines, PortInfo{Port: 5353, PID: 3333, Protocol: "UDP"})
	if !ok {
		t.Fatal("expected selected UDP binding to be found")
	}
	if pid != "3333" {
		t.Fatalf("expected UDP PID 3333, got %q", pid)
	}
}

func TestEvaluateRecommendationKeepsWindowsRpcOpen(t *testing.T) {
	recommendation, _ := evaluateRecommendation(PortInfo{
		Port:     135,
		Process:  "PID_1234",
		Protocol: "TCP",
	}, 0)

	if recommendation == "建议关闭" {
		t.Fatal("port 135 must not be recommended for closing")
	}
}

func TestValidateCloseAllowedBlocksWindowsRpc(t *testing.T) {
	err := validateCloseAllowed(PortInfo{
		Port:     135,
		PID:      1234,
		Protocol: "TCP",
	})

	if err == nil {
		t.Fatal("expected port 135 close to be blocked")
	}
}

func TestEvaluateRecommendationRequiresConfirmationForOrdinaryIdlePort(t *testing.T) {
	recommendation, _ := evaluateRecommendation(PortInfo{
		Port:     5040,
		Process:  "dev-server.exe",
		Protocol: "TCP",
	}, 0)

	if recommendation == "建议关闭" {
		t.Fatal("ordinary idle ports must require confirmation instead of direct close advice")
	}
}

func TestQuickScanCoversOnlyRiskReviewPorts(t *testing.T) {
	if !isQuickScanPort(135) {
		t.Fatal("quick scan should include protected Windows ports")
	}
	if !isQuickScanPort(3306) {
		t.Fatal("quick scan should include high-risk service ports")
	}
	if isQuickScanPort(80) {
		t.Fatal("quick scan should not include ordinary common ports")
	}
}

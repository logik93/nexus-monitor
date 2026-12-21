package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"time"
)

func recoveryPolicy(s *mgr.Service) {
	check(s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 15 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 60 * time.Second},
		{Type: mgr.NoAction},
	}, 3600))
	check(s.SetRecoveryActionsOnNonCrashFailures(true))
}
func serviceDescription() string {
	h, e := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if e != nil {
		return "Brak dostępu do stanu usług Windows"
	}
	defer windows.CloseServiceHandle(h)
	v, e := windows.OpenService(h, u("NexusMonitor"), windows.SERVICE_QUERY_STATUS)
	if e == windows.ERROR_SERVICE_DOES_NOT_EXIST {
		return "Usługa nie jest zainstalowana"
	}
	if e != nil {
		return "Nie można odczytać stanu NexusMonitor"
	}
	s := mgr.Service{Handle: v, Name: "NexusMonitor"}
	defer s.Close()
	st, e := s.Query()
	if e != nil {
		return "Brak odpowiedzi menedżera usług"
	}
	switch st.State {
	case svc.Running:
		return fmt.Sprintf("Usługa działa (PID %d), brak świeżego stanu agenta", st.ProcessId)
	case svc.Stopped:
		return fmt.Sprintf("Usługa zatrzymana. Kod Windows %d, kod usługi %d", st.Win32ExitCode, st.ServiceSpecificExitCode)
	case svc.StartPending:
		return "Trwa uruchamianie usługi"
	case svc.StopPending:
		return "Trwa zatrzymywanie usługi"
	}
	return fmt.Sprintf("Stan usługi %d", st.State)
}

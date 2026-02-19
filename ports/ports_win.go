package ports

import (
	"errors"
	"fmt"
	"github.com/tailscale/wf"
	"golang.org/x/sys/windows"
	"os"
)

func ConfigureWindowsFirewall(port int) error {
	//cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=\"MyGoAppPort\"", "dir=in", "protocol=TCP", "localport=8080", "action=allow")
	//cmd1 := exec.Command("netsh", "advfirewall firewall set rule group=\"Network Discovery\" new enable=Yes")
	//cmd2 := exec.Command("netsh", "advfirewall firewall set rule group=\"Обнаружение сети\" new enable=Yes")
	//namePtr, _ := windows.UTF16PtrFromString("\\\\.\\COM18009")
	//windows.CreateFile(namePtr, windows.O_RDONLY)
	panic("Not implemented")
}

const FILEWALL_RULE_NAME = "share1BOOB"

func AddWFRule() error {
	fmt.Println("Adding WF Rule")
	session, err := wf.New(&wf.Options{
		Name:    FILEWALL_RULE_NAME,
		Dynamic: false,
	})
	if err != nil {
		return err
	}
	defer session.Close()

	guid, _ := windows.GenerateGUID()
	execPath, _ := os.Executable()
	appID, _ := wf.AppID(execPath)
	err = session.AddRule(&wf.Rule{
		ID:          wf.RuleID(guid),
		Name:        FILEWALL_RULE_NAME,
		Description: FILEWALL_RULE_NAME,
		Layer:       wf.LayerALEAuthRecvAcceptV4,
		Weight:      800,
		Persistent:  false,
		Conditions: []*wf.Match{
			{
				Field: wf.FieldALEAppID,
				Op:    wf.MatchTypeEqual,
				Value: appID,
			},
		},
		Action: wf.ActionPermit,
	})

	if err != nil {
		return err
	}
	return nil
}

func RemoveWFRule() error {
	fmt.Println("Removing WF Rule")
	session, err := wf.New(&wf.Options{
		Name:    FILEWALL_RULE_NAME + "_remove",
		Dynamic: false,
	})
	if err != nil {
		return err
	}
	defer session.Close()

	rules, err := session.Rules()
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if rule.Name == FILEWALL_RULE_NAME {
			err = session.DeleteRule(rule.ID)
			if err != nil {
				return errors.New(fmt.Sprintf("Error deleting firewall rule %s: %s", rule.Name, err.Error()))
			}
			fmt.Printf("Removed firewall rule %s\n", rule.Name)
		}
	}
	return nil
}

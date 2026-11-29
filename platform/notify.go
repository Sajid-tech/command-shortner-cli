package platform

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func Notify(title, message string) {
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("osascript", "-e", fmt.Sprintf("display notification %q with title %q", message, title)).Start()
	case "windows":
		ps := `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null;` +
			`$t = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02);` +
			`$x = $t.GetElementsByTagName('text'); $x.Item(0).AppendChild($t.CreateTextNode($env:BOOST_N_TITLE)) | Out-Null;` +
			`$x.Item(1).AppendChild($t.CreateTextNode($env:BOOST_N_MSG)) | Out-Null;` +
			`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('boost').Show([Windows.UI.Notifications.ToastNotification]::new($t))`
		cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
		cmd.Env = append(os.Environ(), "BOOST_N_TITLE="+title, "BOOST_N_MSG="+message)
		_ = cmd.Start()
	default:
		if _, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command("notify-send", "-a", "boost", title, message).Start()
		}
	}
	fmt.Fprint(os.Stderr, "\a")
}

package safety

import "testing"

func TestDangerousCommands(t *testing.T) {
	cases := []string{
		"rm -rf node_modules", "rm -fr build", "rm --recursive --force x",
		"git push --force", "git push origin main -f", "git reset --hard HEAD~1", "git clean -fd",
		"psql -c 'DROP TABLE users'", "mysql -e 'truncate table logs'", "kubectl delete pod x",
		"docker system prune -af", "terraform destroy", "Remove-Item C:\\x -Recurse -Force",
		"rmdir /s /q build", "dd if=x.img of=/dev/sda", "sudo shutdown now", "npm publish --force",
		"git commit --no-verify",
	}
	for _, c := range cases {
		if reason, ok := Dangerous(c); !ok || reason == "" {
			t.Errorf("%q should be dangerous", c)
		}
	}
}

func TestSafeCommands(t *testing.T) {
	for _, c := range []string{"rm file.txt", "git push", "npm run build", "echo drop it", "git reset --soft HEAD~1", "docker ps", "ls -rf"} {
		if _, ok := Dangerous(c); ok {
			t.Errorf("%q should be safe", c)
		}
	}
}

func TestEveryRuleHasReason(t *testing.T) {
	for _, r := range Rules {
		if r.Reason == "" || r.Pattern == nil {
			t.Fatal("rule without reason")
		}
	}
}

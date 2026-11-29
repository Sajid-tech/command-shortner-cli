# Safety

## Dangerous commands

boost asks before running commands that look risky, for example:

- `rm -rf`, `Remove-Item -Recurse -Force`, `rmdir /s /q`
- `git push --force`, `git reset --hard`, `git clean -f`
- `DROP TABLE`, `TRUNCATE TABLE`, `DELETE FROM x` without a `WHERE`
- `kubectl delete`, `terraform destroy`, `docker system prune -a`
- `mkfs`, `dd of=/dev/...`, `shutdown`, `--force`, `--no-verify`

Skip the question with `--yes`, or turn this off with `safety: false` in settings. Without a terminal (in scripts), boost shows a warning and runs anyway.

## Your own questions

```yaml
aliases:
  deploy:
    run: ./deploy.sh
    confirm: Deploy to PRODUCTION?
```

Without a terminal, an alias with `confirm` refuses to run unless you pass `--yes` (or set `BOOST_YES=1`).

## Guards

```yaml
aliases:
  deploy:
    run: ./deploy.sh
    require:
      branch: main
      clean_git: true
      tools: [docker, kubectl]
      files: [.env]
      env: [AWS_PROFILE]
```

If any guard fails, boost explains why and doesn't run the command. Guards also apply inside workflows and to AI agents.

## Environment profiles

```bash
boost deploy --env staging
boost deploy --env prod       # always asks first
```

See [configuration](configuration.md#envs).

## Secrets

```bash
boost secret set API_TOKEN
boost secret list
boost secret get API_TOKEN          # shows a masked value
boost secret get API_TOKEN --show   # shows the real value
boost secret rm API_TOKEN
```

Use them as `{{secret:API_TOKEN}}`. Secrets are stored in your operating system's keychain (macOS Keychain, Windows Credential Manager, or the Secret Service on Linux). They never appear in config files, history, logs or on screen; boost shows `••••` instead.

On build servers with no keychain, boost reads an environment variable with the same name instead.

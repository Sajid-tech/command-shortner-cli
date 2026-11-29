package packs

import "github.com/Sajid-tech/command-shortner-cli/domain"

var dockerPack = Pack{
	Name: "docker",
	Desc: "Docker and Docker Compose shortcuts",
	Aliases: map[string]*domain.Alias{
		"dps":    a("docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'", "Running containers"),
		"dlogs":  a("docker logs -f --tail=100 {{container: docker ps --format '{{.Names}}'}}", "Follow logs of a container"),
		"dex":    a("docker exec -it {{container: docker ps --format '{{.Names}}'}} {{shell=sh}}", "Open a shell inside a container"),
		"dstop":  a("docker stop {{container: docker ps --format '{{.Names}}'}}", "Stop a container"),
		"dcu":    a("docker compose up -d", "Start compose services in the background"),
		"dcd":    a("docker compose down", "Stop compose services"),
		"dcl":    a("docker compose logs -f --tail=100", "Follow compose logs"),
		"dprune": a("docker system prune -f", "Remove unused Docker data"),
	},
}

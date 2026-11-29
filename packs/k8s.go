package packs

import "github.com/Sajid-tech/command-shortner-cli/domain"

var k8sPack = Pack{
	Name: "k8s",
	Desc: "Kubernetes (kubectl) shortcuts",
	Aliases: map[string]*domain.Alias{
		"kp":    a("kubectl get pods", "List pods"),
		"kl":    a("kubectl logs -f {{pod: kubectl get pods -o name}}", "Follow logs of a pod"),
		"kex":   a("kubectl exec -it {{pod: kubectl get pods -o name}} -- {{shell=sh}}", "Open a shell in a pod"),
		"kdesc": a("kubectl describe {{pod: kubectl get pods -o name}}", "Describe a pod"),
		"kctx":  a("kubectl config use-context {{context: kubectl config get-contexts -o name}}", "Switch cluster context"),
		"kns":   a("kubectl config set-context --current --namespace={{namespace: kubectl get ns -o name | sed 's#namespace/##'}}", "Switch namespace"),
	},
}

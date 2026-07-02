// main.go
package main

import (
	"context"
	"fmt"
	"os"

	k8s "github.com/FerRiosCosta/go-k8s-health-reporter/internal/kubernetes"
	"github.com/FerRiosCosta/go-k8s-health-reporter/internal/reporter"
)

func main() {
	// Build the Kubernetes client using the kubeconfig minikube wrote in post 2.
	// This is the same file kubectl uses — no extra setup needed.
	kubeconfigPath := os.Getenv("HOME") + "/.kube/config"
	kube, err := k8s.NewClient(kubeconfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect to cluster: %v\n", err)
		os.Exit(1)
	}

	// Build the reporter with the client injected.
	r := reporter.New(kube)

	// Generate and print the report.
	ctx := context.Background()
	report, err := r.Generate(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to generate report: %v\n", err)
		os.Exit(1)
	}

	r.Print(os.Stdout, report)
}

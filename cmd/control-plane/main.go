package main

import "github.com/QuantumNous/new-api/internal/bootstrap"

func main() {
	bootstrap.RunPluginCLIIfRequested()
	bootstrap.RunControlPlane()
}

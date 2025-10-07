package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/geanbleu/myreplica/internal/config"
	"github.com/geanbleu/myreplica/internal/replicator"
)

func main() {
	// Chargement de la configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erreur de configuration: %v", err)
	}

	// Création du réplicateur
	repl, err := replicator.New(cfg)
	if err != nil {
		log.Fatalf("Erreur création réplicateur: %v", err)
	}
	defer repl.Close()

	// Gestion des signaux pour arrêt propre
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Signal reçu, arrêt en cours...")
		cancel()
	}()

	// Démarrage de la réplication
	if err := repl.Start(ctx); err != nil {
		log.Fatalf("Erreur réplication: %v", err)
	}
}
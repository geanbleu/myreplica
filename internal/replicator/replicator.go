package replicator

import (
	"context"
	"fmt"
	"log"

	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
	"github.com/geanbleu/myreplica/internal/config"
	"github.com/geanbleu/myreplica/internal/handler"
)

type Replicator struct {
	syncer  *replication.BinlogSyncer
	handler *handler.EventHandler
	cfg     *config.Config
}

func New(cfg *config.Config) (*Replicator, error) {
	syncerCfg := replication.BinlogSyncerConfig{
		ServerID: cfg.ServerID,
		Flavor:   "mysql",
		Host:     cfg.MySQL.Host,
		Port:     cfg.MySQL.Port,
		User:     cfg.MySQL.User,
		Password: cfg.MySQL.Password,
	}

	syncer := replication.NewBinlogSyncer(syncerCfg)

	return &Replicator{
		syncer:  syncer,
		handler: handler.NewEventHandler(),
		cfg:     cfg,
	}, nil
}

func (r *Replicator) Start(ctx context.Context) error {
	// Démarrer depuis le début du binlog
	// En production, tu voudrais sauvegarder et restaurer la position
	streamer, err := r.syncer.StartSync(mysql.Position{
		Name: "",
		Pos:  0,
	})
	if err != nil {
		return fmt.Errorf("erreur StartSync: %w", err)
	}

	log.Println("Réplication démarrée")

	for {
		select {
		case <-ctx.Done():
			log.Println("Arrêt de la réplication")
			return nil
		default:
			ev, err := streamer.GetEvent(ctx)
			if err != nil {
				if err == context.Canceled {
					return nil
				}
				log.Printf("Erreur GetEvent: %v", err)
				continue
			}

			// Traiter l'événement
			if err := r.handler.Handle(ev); err != nil {
				log.Printf("Erreur traitement événement: %v", err)
			}
		}
	}
}

func (r *Replicator) Close() {
	if r.syncer != nil {
		r.syncer.Close()
	}
}
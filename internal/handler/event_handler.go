package handler

import (
	"log"

	"github.com/go-mysql-org/go-mysql/replication"
)

type EventHandler struct {
	// Ajoute tes dépendances ici (cache, DB, etc.)
}

func NewEventHandler() *EventHandler {
	return &EventHandler{}
}

func (h *EventHandler) Handle(ev *replication.BinlogEvent) error {
	switch e := ev.Event.(type) {
	case *replication.RowsEvent:
		return h.handleRowsEvent(e)
	case *replication.QueryEvent:
		return h.handleQueryEvent(e)
	default:
		// Ignorer les autres types d'événements
		return nil
	}
}

func (h *EventHandler) handleRowsEvent(e *replication.RowsEvent) error {
	// e.Action peut être "insert", "update", ou "delete"
	log.Printf("RowsEvent: table=%s.%s, action=%s, rows=%d",
		string(e.Table.Schema),
		string(e.Table.Table),

		len(e.Rows))

	// Traitement selon l'action
	// switch e.EventType {
	// case replication.InsertAction:
	// 	// Gérer les insertions
	// 	for _, row := range e.Rows {
	// 		log.Printf("  INSERT: %v", row)
	// 	}
	// case replication.UpdateAction:
	// 	// Gérer les mises à jour (les lignes viennent par paires: avant/après)
	// 	for i := 0; i < len(e.Rows); i += 2 {
	// 		log.Printf("  UPDATE: %v -> %v", e.Rows[i], e.Rows[i+1])
	// 	}
	// case replication.DeleteAction:
	// 	// Gérer les suppressions
	// 	for _, row := range e.Rows {
	// 		log.Printf("  DELETE: %v", row)
	// 	}
	// }

	return nil
}

func (h *EventHandler) handleQueryEvent(e *replication.QueryEvent) error {
	log.Printf("QueryEvent: schema=%s, query=%s",
		string(e.Schema),
		string(e.Query))
	return nil
}
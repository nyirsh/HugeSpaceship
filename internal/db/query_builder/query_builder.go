package query_builder

import (
	"context"
	"encoding/xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/HugeSpaceship/HugeSpaceship/internal/matching"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	httpUtils "github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"strconv"
)

func RunQuery(conn *pgxpool.Conn, filter SearchFilter, data lbp_xml.PaginationData) (slot.PaginatedSlotList[slot.SearchSlot], error) {
	tx, err := conn.Begin(context.Background())
	defer tx.Rollback(context.Background())
	if err != nil {
		return slot.PaginatedSlotList[slot.SearchSlot]{}, err
	}
	slots, err := filter.RunQuery(tx, int(data.Domain), data.Start, data.Size, data.Labels)
	if err != nil {
		return slots, err
	}
	for i := range slots.Slots {
		slots.Slots[i].PlayerCount = levelPlayerCount(data.Domain, slots.Slots[i].ID)
	}
	return slots, db.SetViewerSlotFields(tx, slots.Slots, data.Viewer)
}

func RunWebQuery(conn *pgxpool.Conn, filter SearchFilter, start, pageSize uint) ([]slot.SearchSlot, error) {
	tx, err := conn.Begin(context.Background())
	defer tx.Rollback(context.Background())
	if err != nil {
		return nil, err
	}
	slots, err := filter.RunQuery(tx, -1, start, pageSize, nil)
	return slots.Slots, err
}

func RenderQuery(conn *pgxpool.Conn, w http.ResponseWriter, r *http.Request, filter SearchFilter) {
	pageData, err := lbp_xml.GetPaginationData(r)
	if err != nil {
		httpUtils.HttpLog(w, http.StatusBadRequest, "Invalid pagination data")
		return
	}

	slots, err := RunQuery(conn, filter, pageData)
	if err != nil {
		httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to fetch level")
		return
	}

	slotBytes, err := xml.Marshal(slots)
	if err != nil {
		httpUtils.HttpLog(w, http.StatusInternalServerError, "Failed to marshal XML")
		return
	}
	_, err = w.Write(slotBytes)
	if err != nil {
		panic(err)
	}
}

// levelPlayerCount is how many players are in a published level right now
func levelPlayerCount(domain uint, id string) uint64 {
	levelID, err := strconv.Atoi(id)
	if err != nil {
		return 0
	}
	return uint64(matching.Rooms.PlayersInLevel(domain, matching.SlotOnline, levelID))
}

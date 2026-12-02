package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The resource surface mirrors the read tools: a client that can subscribe gets
// the same bytes without polling. One serializer serves both, so a difference
// between them is a bug rather than a second opinion.
const (
	uriSession = "iecscope://session"
	uriObjects = "iecscope://objects"
	uriLedger  = "iecscope://ledger/"
)

func (a *App) addResources(srv *mcpsdk.Server) {
	srv.AddResource(&mcpsdk.Resource{
		URI:         uriSession,
		Name:        "session",
		Title:       "Session status",
		Description: "The connection state, endpoint, frame counts and ledger size.",
		MIMEType:    "application/json",
	}, a.readSession)

	srv.AddResource(&mcpsdk.Resource{
		URI:         uriObjects,
		Name:        "objects",
		Title:       "Information objects",
		Description: "The latest value table, one JSON object per address.",
		MIMEType:    "application/json",
	}, a.readObjects)

	srv.AddResourceTemplate(&mcpsdk.ResourceTemplate{
		URITemplate: "iecscope://ledger/{seq}",
		Name:        "ledger-frame",
		Title:       "Ledger frame",
		Description: "One telegram decoded into fields, by ledger sequence number.",
		MIMEType:    "application/json",
	}, a.readFrameResource)
}

func (a *App) readSession(_ context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	return jsonResource(req.Params.URI, a.status())
}

func (a *App) readObjects(_ context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	entries := a.sess.Objects().Snapshot()
	rows := make([]objectRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, objectRow{
			CA: e.CA, IOA: e.IOA, Type: e.Type.String(), Value: e.Value,
			Quality: qualityBits(e.Quality), Time: e.Time,
			COT: e.COT.String(), Updates: e.Updates,
		})
	}
	return jsonResource(req.Params.URI, struct {
		Rows  int         `json:"rows"`
		Items []objectRow `json:"items"`
	}{Rows: len(rows), Items: rows})
}

func (a *App) readFrameResource(_ context.Context, req *mcpsdk.ReadResourceRequest) (*mcpsdk.ReadResourceResult, error) {
	seq, err := strconv.ParseUint(strings.TrimPrefix(req.Params.URI, uriLedger), 10, 64)
	if err != nil || seq == 0 {
		return nil, mcpsdk.ResourceNotFoundError(req.Params.URI)
	}
	data, e := a.frameData(seq)
	if e != nil {
		return nil, mcpsdk.ResourceNotFoundError(req.Params.URI)
	}
	return jsonResource(req.Params.URI, data)
}

func jsonResource(uri string, v any) (*mcpsdk.ReadResourceResult, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &mcpsdk.ReadResourceResult{
		Contents: []*mcpsdk.ResourceContents{{
			URI:      uri,
			MIMEType: "application/json",
			Text:     string(body),
		}},
	}, nil
}

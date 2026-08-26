package store

import "encoding/json"

type Snapshot struct {
	Version int               `json:"version"`
	Data    map[string][]byte `json:"data"`
}

func EncodeSnapshot(snapshot map[string][]byte) ([]byte, error) {
	return json.Marshal(Snapshot{Version: 1, Data: snapshot})
}

func DecodeSnapshot(encoded []byte) (map[string][]byte, error) {
	var snapshot Snapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil {
		return nil, err
	}
	if snapshot.Data == nil {
		snapshot.Data = make(map[string][]byte)
	}
	return snapshot.Data, nil
}

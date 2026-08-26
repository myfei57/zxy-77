package store

func Size(st Store) (int, error) {
	snapshot, err := st.Snapshot()
	if err != nil {
		return 0, err
	}
	total := 0
	for _, value := range snapshot {
		total += len(value)
	}
	return total, nil
}

func Count(st Store) (int, error) {
	keys, err := st.Keys()
	if err != nil {
		return 0, err
	}
	return len(keys), nil
}

package pgm

// Хранит пути к файлам или SQL отката из истории базы данных.

// Migration holds file paths on disk or the rollback SQL in Down for stored history.
type Migration struct {
	Name string `json:"name"`
	Up   string `json:"up"`
	Down string `json:"down"`
}

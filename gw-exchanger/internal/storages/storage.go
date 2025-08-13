package storages

type RatesStorage interface {
	// GetRate возвращает курс (from -> to)
	GetRate(from, to string) (float32, error)
	// GetAllRates возвращает все сохранённые курсы. Ключ составляется FROM_TO.
	GetAllRates() (map[string]float32, error)
}

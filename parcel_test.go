package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	res, err1 := store.Add(parcel)
	if err1 != nil {
		t.Fatal(err1)
	}
	require.NoError(t, err1)
	require.NotEmpty(t, res)

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	res1, err2 := store.Get(res)
	if err2 != nil {
		t.Fatal(err2)
	}
	require.Equal(t, parcel.Client, res1.Client)
	require.Equal(t, parcel.Status, res1.Status)
	require.Equal(t, parcel.Address, res1.Address)
	require.Equal(t, parcel.CreatedAt, res1.CreatedAt)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err3 := store.Delete(res)
	if err3 != nil {
		t.Fatal(err3)
	}
	_, err4 := store.Get(res)
	require.Error(t, err4)

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	store := NewParcelStore(db)
	parcel := getTestParcel()
	res, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, err)
	require.NotEmpty(t, res)

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err1 := store.SetAddress(res, newAddress)
	if err1 != nil {
		t.Fatal(err1)
	}

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	res1, err2 := store.Get(res)
	if err2 != nil {
		t.Fatal(err2)
	}
	require.Equal(t, newAddress, res1.Address)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	store := NewParcelStore(db)
	parcel := getTestParcel()
	res, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
	}
	require.NoError(t, err)
	require.NotEmpty(t, res)

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err1 := store.SetStatus(res, ParcelStatusRegistered)
	if err1 != nil {
		t.Fatal(err1)
	}

	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	res1, err2 := store.Get(res)
	if err2 != nil {
		t.Fatal(err2)
	}
	require.Equal(t, parcel.Status, res1.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	store := NewParcelStore(db)
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		if err != nil {
			t.Fatal(err)
		}
		require.NotEmpty(t, id)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err1 := store.GetByClient(parcels[0].Client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	if err1 != nil {
		t.Fatal(err1)
	}
	require.Equal(t, len(parcels), len(storedParcels))

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		storedParcel, ok := parcelMap[parcel.Number]
		require.True(t, ok)
		require.Equal(t, parcel, storedParcel)
	}
}

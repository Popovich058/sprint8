package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	_ "modernc.org/sqlite"
)

var (
	// randSource — источник псевдослучайных чисел.
	// Для повышения уникальности в качестве seed используется текущее время в unix-формате (в виде числа)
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
	db, err := sql.Open("sqlite", "tracker.db")
	assert.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// get 
	retrievedParcel, err := store.Get(id)
	assert.NoError(t, err, "error when receiving a parcel")

	// check all fields
	assert.Equal(t, parcel.Client, retrievedParcel.Client, "the Client field does not match")
	assert.Equal(t, parcel.Status, retrievedParcel.Status, "the Status field does not match")
	assert.Equal(t, parcel.Address, retrievedParcel.Address, "the Address field does not match")
	assert.Equal(t, parcel.CreatedAt, retrievedParcel.CreatedAt, "the createdAt field does not match")
	assert.Equal(t, id, retrievedParcel.Number, "the Number (ID) field does not match")

	// delete
	err = store.Delete(id)
	assert.NoError(t, err, "error when deleting a parcel")

	// check delete
	_, err = store.Get(id)
	assert.Error(t, err, "the package should be deleted, but it is found in the database")
}
// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	assert.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	assert.NoError(t, err)

	// check
	updatedParcel, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, newAddress, updatedParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	assert.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	// set status
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	assert.NoError(t, err)

	// check
	updatedParcel, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, newStatus, updatedParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	assert.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	// add
	for _, parcel := range parcels {
		id, err := store.Add(parcel)
		assert.NoError(t, err)
		assert.Greater(t, id, 0)

		parcel.Number = id
		parcelMap[id] = parcel
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	assert.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))

	// check
	for _, p := range storedParcels {
		expected, ok := parcelMap[p.Number]
		assert.True(t, ok)
		assert.Equal(t, expected.Client, p.Client)
		assert.Equal(t, expected.Status, p.Status)
		assert.Equal(t, expected.Address, p.Address)
	}
}

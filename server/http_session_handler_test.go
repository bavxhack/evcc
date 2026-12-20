package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/evcc-io/evcc/core/session"
	"github.com/evcc-io/evcc/db"
	"github.com/evcc-io/evcc/server/assets"
	"github.com/evcc-io/evcc/util/locale"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestSessionHandlerFilter(t *testing.T) {
	local := time.Local
	t.Cleanup(func() { time.Local = local })

	var err error
	time.Local, err = time.LoadLocation("Pacific/Auckland")
	require.NoError(t, err)

	require.NoError(t, db.NewInstance("sqlite", ":memory:"))
	require.NoError(t, db.Instance.AutoMigrate(new(session.Session)))

	for _, ts := range []time.Time{
		time.Date(2026, 4, 30, 23, 59, 0, 0, time.Local),
		time.Date(2026, 5, 1, 0, 1, 0, 0, time.Local),
		// local May 1 00:30, stored with another offset
		time.Date(2026, 4, 30, 12, 30, 0, 0, time.UTC),
		time.Date(2026, 5, 31, 23, 59, 0, 0, time.Local),
		// after daylight saving started on september 27
		time.Date(2026, 9, 30, 23, 59, 0, 0, time.Local),
		time.Date(2026, 6, 1, 0, 1, 0, 0, time.Local),
		time.Date(2027, 1, 1, 0, 1, 0, 0, time.Local),
	} {
		require.NoError(t, db.Instance.Create(&session.Session{
			Created:       ts,
			Finished:      ts.Add(time.Hour),
			ChargedEnergy: 1.0,
		}).Error)
	}

	for _, tc := range []struct {
		query string
		code  int
		count int
	}{
		{"", http.StatusOK, 7},
		{"year=2026", http.StatusOK, 6},
		{"year=2026&month=9", http.StatusOK, 1},
		{"year=2026&month=10", http.StatusOK, 0},
		{"year=2026&month=5", http.StatusOK, 3},
		{"year=2026&month=05", http.StatusOK, 3},
		{"year=2026&month=6", http.StatusOK, 1},
		{"year=2026&month=0", http.StatusBadRequest, 0},
		{"month=5", http.StatusBadRequest, 0},
		{"year=2026&month=13", http.StatusBadRequest, 0},
		{"year=abc", http.StatusBadRequest, 0},
		{"year=2000", http.StatusBadRequest, 0},
		{"year=2026&month=abc", http.StatusBadRequest, 0},
		{"vehicle=%ZZ", http.StatusBadRequest, 0},
	} {
		rec := httptest.NewRecorder()
		sessionHandler(rec, httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil))
		require.Equal(t, tc.code, rec.Code, tc.query)

		if tc.code != http.StatusOK {
			continue
		}

		var got session.Sessions
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		require.Len(t, got, tc.count, tc.query)
	}
}

func TestSessionExportFilters(t *testing.T) {
	local, i18n := time.Local, assets.I18n
	bundle, localizer, language := locale.Bundle, locale.Localizer, locale.Language
	t.Cleanup(func() {
		time.Local, assets.I18n = local, i18n
		locale.Bundle, locale.Localizer, locale.Language = bundle, localizer, language
	})
	var err error
	time.Local, err = time.LoadLocation("Europe/Berlin")
	require.NoError(t, err)
	assets.I18n = os.DirFS("../i18n")
	require.NoError(t, locale.Init())

	previous := db.Instance
	require.NoError(t, db.NewInstance("sqlite", ":memory:"))
	sqlDB, err := db.Instance.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, sqlDB.Close())
		db.Instance = previous
	})
	require.NoError(t, db.Instance.AutoMigrate(new(session.Session)))

	monthStart := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	nextMonth := monthStart.AddDate(0, 1, 0)
	vehicle, loadpoint := " Früherer Golf & Co. ", "Garage Süd + Alt"
	duration := 90 * time.Minute
	for _, row := range []session.Session{
		{ID: 1, Created: monthStart, Vehicle: vehicle, Loadpoint: loadpoint, ChargedEnergy: 5.25},
		{ID: 2, Created: nextMonth.Add(-time.Minute).UTC(), Vehicle: vehicle, Loadpoint: loadpoint, ChargedEnergy: 7.5},
		{ID: 3, Created: nextMonth.UTC(), Vehicle: vehicle, Loadpoint: loadpoint, ChargedEnergy: 3},
		{ID: 4, Created: monthStart.Add(-time.Second).UTC(), Vehicle: vehicle, Loadpoint: loadpoint, ChargedEnergy: 3},
		{ID: 5, Created: monthStart, Vehicle: vehicle, Loadpoint: "Nebenan", ChargedEnergy: 3},
		{ID: 6, Created: monthStart, Vehicle: "Anderes Auto", Loadpoint: loadpoint, ChargedEnergy: 3},
		{ID: 7, Created: monthStart, ChargedEnergy: 3},
		{ID: 8, Created: monthStart, ChargedEnergy: 3},
		{ID: 9, Created: monthStart, Vehicle: vehicle, Loadpoint: loadpoint, ChargedEnergy: 0.01},
	} {
		row.Finished = row.Created.Add(duration)
		row.ChargeDuration = &duration
		require.NoError(t, db.Instance.Create(&row).Error)
	}
	require.NoError(t, db.Instance.Exec("UPDATE sessions SET vehicle = NULL, loadpoint = NULL WHERE id = 8").Error)

	request := func(params url.Values) *httptest.ResponseRecorder {
		params.Set("year", "2026")
		params.Set("month", "12")
		rec := httptest.NewRecorder()
		sessionHandler(rec, httptest.NewRequest(http.MethodGet, "/api/sessions?"+params.Encode(), nil))
		require.Equal(t, http.StatusOK, rec.Code)
		return rec
	}

	for _, tc := range []struct {
		params url.Values
		ids    []uint
	}{
		{url.Values{}, []uint{2, 8, 7, 6, 5, 1}},
		{url.Values{"vehicle": {vehicle}}, []uint{2, 5, 1}},
		{url.Values{"loadpoint": {loadpoint}}, []uint{2, 6, 1}},
		{url.Values{"vehicle": {vehicle}, "loadpoint": {loadpoint}, "format": {"json"}}, []uint{2, 1}},
		{url.Values{"vehicle": {""}, "loadpoint": {""}}, []uint{8, 7}},
		{url.Values{"vehicle": {"Früherer Golf & Co."}}, nil},
		{url.Values{"loadpoint": {"%' OR 1=1 --"}}, nil},
	} {
		rec := request(tc.params)
		var sessions session.Sessions
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sessions))
		var ids []uint
		for _, session := range sessions {
			ids = append(ids, session.ID)
		}
		require.Equal(t, tc.ids, ids, tc.params.Encode())
	}

	params := url.Values{"vehicle": {vehicle}, "loadpoint": {loadpoint}, "format": {"csv"}, "lang": {"de"}}
	csv := request(params)
	require.Contains(t, csv.Body.String(), loadpoint)
	require.NotContains(t, csv.Body.String(), "Nebenan")
	require.NotContains(t, csv.Body.String(), "Anderes Auto")

	params.Set("format", "xlsx")
	rec := request(params)
	require.Equal(t, `attachment; filename="session-2026-12.xlsx"`, rec.Header().Get("Content-Disposition"))
	workbook, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, workbook.Close()) })
	rows, err := workbook.GetRows(workbook.GetSheetName(0), excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Len(t, rows, 3)
	require.Equal(t, "Fahrzeug", rows[0][4])
	for i, energy := range []string{"7.5", "5.25"} {
		row := rows[i+1]
		require.Equal(t, loadpoint, row[2])
		require.Equal(t, vehicle, row[4])
		require.Empty(t, row[5])
		require.Equal(t, energy, row[8])
		for _, column := range []int{0, 1, 9} {
			_, err := strconv.ParseFloat(row[column], 64)
			require.NoError(t, err)
		}
	}
}

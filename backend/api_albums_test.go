// API Test

package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/AgustinSRG/PersonalMediaVault/backend/test_utils"
)

func Albums_API_Test_Create_Album(server *httptest.Server, session string, t *testing.T, name string) (albumId uint64, e error) {
	// Create album
	body, err := json.Marshal(CreateAlbumAPIBody{
		Name: name,
	})

	if err != nil {
		t.Error(err)
		return 0, err
	}

	statusCode, bodyResponseBytes, err := test_utils.DoTestRequest(server, "POST", "/api/albums", body, session)

	if err != nil {
		t.Error(err)
		return 0, err
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res1 := CreateAlbumAPIResponse{}

	err = json.Unmarshal(bodyResponseBytes, &res1)

	if err != nil {
		t.Error(err)
		return 0, err
	}

	// Check

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(res1.Id), nil, session)

	if err != nil {
		t.Error(err)
		return 0, err
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res2 := AlbumAPIDetail{}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return 0, err
	}

	if res2.Name != name {
		t.Error(test_utils.ErrorMismatch("AlbumName", res2.Name, name))
	}

	return res1.Id, nil
}

func Albums_API_Test(server *httptest.Server, session string, t *testing.T) {
	initialPassword := os.Getenv("VAULT_INITIAL_PASSWORD")

	if initialPassword == "" {
		initialPassword = core.VAULT_DEFAULT_PASSWORD
	}

	// Create albums

	album1Name := "Album 1"
	album2Name := "Album 2"

	album1, err := Albums_API_Test_Create_Album(server, session, t, album1Name)

	if err != nil {
		t.Error(err)
		return
	}

	album2, err := Albums_API_Test_Create_Album(server, session, t, album2Name)

	if err != nil {
		t.Error(err)
		return
	}

	// Get albums

	statusCode, bodyResponseBytes, err := test_utils.DoTestRequest(server, "GET", "/api/albums?mode=min", nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res1 := make([]AlbumAPIItemMinified, 0)

	err = json.Unmarshal(bodyResponseBytes, &res1)

	if err != nil {
		t.Error(err)
		return
	}

	containsAlbum1 := false
	containsAlbum2 := false

	for i := 0; i < len(res1); i++ {
		switch res1[i].Id {
		case album1:
			containsAlbum1 = true
			if res1[i].Name != album1Name {
				t.Error(test_utils.ErrorMismatch("AlbumName", res1[i].Name, album1Name))
			}
		case album2:
			containsAlbum2 = true
			if res1[i].Name != album2Name {
				t.Error(test_utils.ErrorMismatch("AlbumName", res1[i].Name, album2Name))
			}
		}
	}

	if !containsAlbum1 {
		t.Errorf("Album list does not contain album 1")
	}

	if !containsAlbum2 {
		t.Errorf("Album list does not contain album 2")
	}

	// Rename album

	album2Name = "Album 2 - Renamed"

	body, err := json.Marshal(RenameAlbumAPIBody{
		Name: album2Name,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/rename", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res2 := AlbumAPIDetail{}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	if res2.Name != album2Name {
		t.Error(test_utils.ErrorMismatch("AlbumName", res2.Name, album2Name))
	}

	// Upload test media

	media1, _, err := UploadTestMedia(server, session, core.MediaTypeImage, "Test Media 1", fmt.Sprint(album1))

	if err != nil {
		t.Error(err)
		return
	}

	media2, _, err := UploadTestMedia(server, session, core.MediaTypeImage, "Test Media 2", fmt.Sprint(album1))

	if err != nil {
		t.Error(err)
		return
	}

	media3, _, err := UploadTestMedia(server, session, core.MediaTypeImage, "Test Media 3", fmt.Sprint(album2))

	if err != nil {
		t.Error(err)
		return
	}

	// Check albums

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album1), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList := []uint64{media1, media2}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media3}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Add media

	body, err = json.Marshal(AlbumMediaAPIBody{
		Id: media2,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/add", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media3, media2}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Remove media

	body, err = json.Marshal(AlbumMediaAPIBody{
		Id: media3,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/remove", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media2}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Set list

	body, err = json.Marshal(AlbumSetListAPIBody{
		List: []uint64{media3, media2, media1},
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/set", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media3, media2, media1}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Move media

	body, err = json.Marshal(AlbumMediaMoveAPIBody{
		Id:       media1,
		Position: 1,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/move", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media3, media1, media2}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Move media (2)

	body, err = json.Marshal(AlbumMediaMoveAPIBody{
		Id:       media1,
		Position: 2,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/move", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media3, media2, media1}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Move media (3)

	body, err = json.Marshal(AlbumMediaMoveAPIBody{
		Id:       media1,
		Position: 0,
	})

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/move", body, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	exceptedList = []uint64{media1, media3, media2}

	if len(res2.List) != len(exceptedList) {
		t.Error(test_utils.ErrorMismatch("AlbumListLength", fmt.Sprint(len(res2.List)), fmt.Sprint(len(exceptedList))))
	}

	for i := 0; i < len(res2.List); i++ {
		if res2.List[i].Id != exceptedList[i] {
			t.Error(test_utils.ErrorMismatch("List["+fmt.Sprint(i)+"]", fmt.Sprint(res2.List[i].Id), fmt.Sprint(exceptedList[i])))
		}
	}

	// Delete album

	statusCode, _, err = test_utils.DoTestRequestWithConfirmation(server, "POST", "/api/albums/"+fmt.Sprint(album2)+"/delete", nil, session, initialPassword, "")

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	statusCode, _, err = test_utils.DoTestRequest(server, "GET", "/api/albums/"+fmt.Sprint(album2), nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 404 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "404"))
	}

	// Check album list again

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/albums", nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res3 := make([]AlbumAPIItem, 0)

	err = json.Unmarshal(bodyResponseBytes, &res3)

	if err != nil {
		t.Error(err)
		return
	}

	containsAlbum1 = false
	containsAlbum2 = false

	for i := 0; i < len(res3); i++ {
		switch res3[i].Id {
		case album1:
			containsAlbum1 = true

			if res3[i].Size != 2 {
				t.Error(test_utils.ErrorMismatch("AlbumSize", fmt.Sprint(res3[i].Size), fmt.Sprint(2)))
			}

		case album2:
			containsAlbum2 = true
		}
	}

	if !containsAlbum1 {
		t.Errorf("Album list does not contain album 1")
	}

	if containsAlbum2 {
		t.Errorf("Album list contains album 2 (deleted)")
	}
}

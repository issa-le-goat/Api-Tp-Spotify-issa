package fonctions

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var AccesTokenVar AccesToken
var Data interface{}
var Type int


type TrackMini struct {
    Name string `json:"name"`
    Artiste string 

    Album struct {
        Name        string `json:"name"`
        ReleaseDate string `json:"release_date"`

        Images []struct {
            Url string `json:"url"`
        } `json:"images"`
    } `json:"album"`

    Artists []struct {
        Name string `json:"name"` 
    } `json:"artists"`
}

type Album struct {
    Items []struct {
        NomAlb string `json:"name"`
        Date   string `json:"release_date"`
        Number int    `json:"total_tracks"`

        Image []struct {
            Url string `json:"url"`
        } `json:"images"`
    } `json:"items"`
}

type AccesToken struct {
	KeyAcces  string `json:"access_token"`
	TypeToken string `json:"token_type"`
}

func RecupsInfos(Url string, TypeKey string, Key string) {
	urlApi := Url

	req, errReq := http.NewRequest(http.MethodGet, urlApi, nil)
	if errReq != nil {
		fmt.Println("Oupss, une erreur est survenue :", errReq.Error())
		return
	}

	req.Header.Add("Authorization", TypeKey+" "+Key)

	client := &http.Client{}
	res, errResp := client.Do(req)
	if errResp != nil {
		fmt.Println("Oupss, une erreur est survenue :", errResp.Error())
		return
	}
	defer res.Body.Close()

	body, errBody := io.ReadAll(res.Body)
	if errBody != nil {
		fmt.Println("Oupss, une erreur est survenue :", errBody.Error())
		return
	}


        var DecodeTrack TrackMini
        var DecodeAlbum Album


    if Type == 0 {
        errJson := json.Unmarshal(body, &DecodeTrack)
        if errJson != nil {
            fmt.Println("Erreur lors du décodage JSON :", errJson.Error())
            fmt.Println("Contenu reçu :", string(body))
            return
        }

        Data = &DecodeTrack
    } else {
        errJson := json.Unmarshal(body, &DecodeAlbum)
        if errJson != nil {
            fmt.Println("Erreur lors du décodage JSON :", errJson.Error())
            fmt.Println("Contenu reçu :", string(body))
            return
        }

        Data = &DecodeAlbum        
    }
	
}

////////////////////////////////////////////////////////////////////////////////////////////////////

func GetKey() {
	// J'ai mis la vraie URL Spotify sinon ça ne marchera jamais
	urlApi := "https://accounts.spotify.com/api/token" 

	Params := url.Values{}
	Params.Add("grant_type", "client_credentials")
	Params.Add("client_id", "2b6c42e90c5146fdbbf8b5a5081874c4")
	Params.Add("client_secret", "f326ce2667114ab684d2e505cc5687b9")

	dataBody := strings.NewReader(Params.Encode())

	req, errReq := http.NewRequest(http.MethodPost, urlApi, dataBody)
	if errReq != nil {
		fmt.Println("Oupss, une erreur est survenue :", errReq.Error())
		return
	}

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	res, errResp := client.Do(req)
	if errResp != nil {
		fmt.Println("Oupss, une erreur est survenue :", errResp.Error())
		return
	}
	defer res.Body.Close()

	body, errBody := io.ReadAll(res.Body)
	if errBody != nil {
		fmt.Println("Oupss, une erreur est survenue :", errBody.Error())
		return
	}

	var DecodeData AccesToken

	errJson := json.Unmarshal(body, &DecodeData)
	if errJson != nil {
		fmt.Println("Erreur lors du décodage JSON :", errJson.Error())
		return
	}

	// CORRECTION IMPORTANTE : L'assignation se fait APRÈS le remplissage
	AccesTokenVar = DecodeData
	
	fmt.Println("Token OK :", AccesTokenVar.KeyAcces)
}
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Esto es lo que tenes que conseguir de la API. 
type pokeAPIResponse struct {
	Name            string `json:"name"`
	BaseExperience  int    `json:"base_experience"`
	Weight          int    `json:"weight"`
	Height          int    `json:"height"`
	Abilities       []struct {
		IsHidden bool `json:"is_hidden"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

// Esta es la respuesta que tenes que devolver, se forma como una estructura para facilitar más. Pero también podrías hacer una función parecida 
// a la que hicimos el día de la prueba, guardando las variables y empaquetando el JSON directamente. 
type detalleResponse struct {
	Nombre      string `json:"nombre"`
	Experiencia int    `json:"experiencia"`
	Peso        int    `json:"peso"`
	Altura      int    `json:"altura"`
	Habilidades []struct {
		Nombre string `json:"nombre"`
	} `json:"habilidades"`
	Tipos []struct {
		Nombre string `json:"nombre"`
	} `json:"tipos"`
}

//Esto es para que no se tarde más de 8 segundos. 
var httpc = &http.Client{Timeout: 8 * time.Second}

//La función de siempre para obtener los datos. 
func obtenerDesdePokeAPI(nombre string) (*pokeAPIResponse, int, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", nombre)
	req, _ := http.NewRequest(http.MethodGet, url, nil)

	res, err := httpc.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, http.StatusNotFound, errors.New("pokemon no encontrado en PokeAPI")
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, http.StatusBadGateway, fmt.Errorf("error remoto: %s", res.Status)
	}

	var p pokeAPIResponse
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		return nil, http.StatusBadGateway, err
	}
	return &p, http.StatusOK, nil
}

func handlerDetalle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	nombre := r.URL.Query().Get("nombre")
	if nombre == "" {
		http.Error(w, `{"error":"falta query param ?nombre"}`, http.StatusBadRequest)
		return
	}

	p, code, err := obtenerDesdePokeAPI(nombre)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), code)
		return
	}

	var out detalleResponse
	out.Nombre = p.Name
	out.Experiencia = p.BaseExperience
	out.Peso = p.Weight
	out.Altura = p.Height

	// Solo habilidades ocultas
	for _, ab := range p.Abilities {
		if ab.IsHidden {
			out.Habilidades = append(out.Habilidades, struct{ Nombre string `json:"nombre"` }{Nombre: ab.Ability.Name})
		}
	}
	// Tipos
	for _, t := range p.Types {
		out.Tipos = append(out.Tipos, struct{ Nombre string `json:"nombre"` }{Nombre: t.Type.Name})
	}

	// Si no tiene habilidades ocultas, devolver arreglo vacío
	json.NewEncoder(w).Encode(out)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/pokemon/v1/detalle", handlerDetalle)

	addr := ":8080"
	log.Printf("Servidor escuchando en %s ...", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

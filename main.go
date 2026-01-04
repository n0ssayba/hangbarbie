package main

import (
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type GameData struct {
	MotMasque      string
	Erreurs        int
	LettresTestees []string
	Status         string
	MotSecret      string

	Level     string
	MaxErreurs int
	HangStage int
}

// --- VARIABLES GLOBALES ---
var (
	motSecret       string
	lettresTrouvees []string
	lettresTestees  []string
	erreurs         int
	status          string

	levelActuel  string
	maxErreurs   int
)

// Charge une liste de mots depuis un fichier
func chargerListeMots(fichier string) []string {
	content, err := os.ReadFile(fichier)
	if err != nil {
		return []string{"SECOURS"}
	}
	lignes := strings.Split(string(content), "\n")
	var mots []string
	for _, l := range lignes {
		m := strings.TrimSpace(l)
		if m != "" {
			mots = append(mots, strings.ToUpper(m))
		}
	}
	if len(mots) == 0 {
		return []string{"SECOURS"}
	}
	return mots
}

// Choisit un mot au hasard selon le niveau
func chargerMotSelonNiveau(level string) string {
	var fichier string

	switch level {
	case "easy":
		fichier = "mots_easy.txt"
	case "medium":
		fichier = "mots_medium.txt"
	case "hard":
		fichier = "mots_hard.txt"
	default:
		fichier = "mots_easy.txt"
		level = "easy"
	}

	mots := chargerListeMots(fichier)
	rand.Seed(time.Now().UnixNano())
	return mots[rand.Intn(len(mots))]
}

// Dessin en 10 étapes (0..10)
// Medium/Hard commencent avec des étapes déjà dessinées (offset)
// Et à la fin du jeu (erreurs = maxErreurs) => stage = 10 (dessin complet)
func calculHangStage(erreurs, maxE int, level string) int {
	// 1) Combien d'étapes déjà dessinées au début ?
	offset := 0
	if level == "medium" {
		offset = 2
	} else if level == "hard" {
		offset = 4
	}

	// 2) Combien d'étapes restent à dessiner avec les erreurs ?
	restant := 10 - offset
	if restant < 0 {
		restant = 0
	}

	// 3) On transforme les erreurs en progression sur "restant"
	//    (quand erreurs=maxE => progression=restant)
	progression := 0
	if maxE > 0 {
		progression = (erreurs * restant) / maxE
	}

	// 4) Stage final = offset + progression
	stage := offset + progression

	// 5) On limite entre 0 et 10
	if stage > 10 {
		stage = 10
	}
	if stage < 0 {
		stage = 0
	}
	return stage
}


func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("templates/home.html")
	tmpl.Execute(w, nil)
}

func newHandler(w http.ResponseWriter, r *http.Request) {
	// Niveau depuis l’URL: /new?level=easy|medium|hard
	level := r.URL.Query().Get("level")
	if level == "" {
		level = "easy"
	}

	levelActuel = level

	// Max erreurs selon niveau
	if level == "easy" {
		maxErreurs = 10
	} else if level == "medium" {
		maxErreurs = 8
	} else {
		maxErreurs = 5
	}

	// Nouveau mot
	motSecret = chargerMotSelonNiveau(levelActuel)

	// Reset
	erreurs = 0
	lettresTestees = []string{}
	lettresTrouvees = []string{}
	status = "en cours"

	http.Redirect(w, r, "/game", http.StatusSeeOther)
}

func gameHandler(w http.ResponseWriter, r *http.Request) {
	affichage := ""
	motComplet := true

	for _, c := range motSecret {
		lettre := string(c)
		trouvee := false

		for _, l := range lettresTrouvees {
			if l == lettre {
				trouvee = true
				break
			}
		}

		if trouvee {
			affichage += lettre + " "
		} else {
			affichage += "_ "
			motComplet = false
		}
	}

	if motComplet {
		status = "gagne"
	} else if erreurs >= maxErreurs {
		status = "perdu"
	}

	data := GameData{
		MotMasque:      affichage,
		Erreurs:        erreurs,
		LettresTestees: lettresTestees,
		Status:         status,
		MotSecret:      motSecret,
		Level:          levelActuel,
		MaxErreurs:     maxErreurs,
		HangStage:      calculHangStage(erreurs, maxErreurs, levelActuel),
	}

	tmpl, _ := template.ParseFiles("templates/game.html")
	tmpl.Execute(w, data)
}

func guessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" && status == "en cours" {
		lettre := strings.ToUpper(r.FormValue("lettre"))

		dejaJoue := false
		for _, l := range lettresTestees {
			if l == lettre {
				dejaJoue = true
				break
			}
		}

		if len(lettre) > 0 && !dejaJoue {
			lettresTestees = append(lettresTestees, lettre)

			if strings.Contains(motSecret, lettre) {
				lettresTrouvees = append(lettresTrouvees, lettre)
			} else {
				erreurs++
			}
		}
	}

	http.Redirect(w, r, "/game", http.StatusSeeOther)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/new", newHandler)
	http.HandleFunc("/game", gameHandler)
	http.HandleFunc("/guess", guessHandler)

	// ✅ ton dossier CSS s’appelle "style"
	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))

	fmt.Println("Serveur démarré : http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Conteneur struct {
	ID     string `json:"ID"`
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	Status string `json:"Status"`
	Ports  string `json:"Ports"`
}

func listerConteneurs() ([]Conteneur, error) {
	cmd := exec.Command("docker", "ps", "-a", "--format", "{{json .}}")
	
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("impossible d'exécuter la commande docker: %w", err)
	}

	lignes := strings.Split(strings.TrimSpace(string(output)), "\n")
	var conteneurs []Conteneur

	for _, ligne := range lignes {
		if strings.TrimSpace(ligne) == "" {
			continue
		}

		var c Conteneur
		err := json.Unmarshal([]byte(ligne), &c)
		if err != nil {
			return nil, fmt.Errorf("erreur lors du décodage JSON: %w", err)
		}

		conteneurs = append(conteneurs, c)
	}

	return conteneurs, nil
}

func nettoyerConteneurs() error {
	fmt.Println("Nettoyage des conteneurs arrêtés en cours...")
	
	cmd := exec.Command("docker", "container", "prune", "-f")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("erreur lors du nettoyage: %w", err)
	}

	fmt.Println(string(output))
	return nil
}

func arreterConteneurs() error {
	fmt.Println("Arrêt de tous les conteneurs en cours...")

	cmd := exec.Command("docker", "ps", "-q")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("erreur lors de la récupération des conteneurs: %w", err)
	}

	ids := strings.Fields(string(output))
	if len(ids) == 0 {
		fmt.Println("Aucun conteneur en cours d'exécution.")
		return nil
	}

	args := append([]string{"stop"}, ids...)
	cmd = exec.Command("docker", args...)
	output, err = cmd.Output()
	if err != nil {
		return fmt.Errorf("erreur lors de l'arrêt des conteneurs: %w", err)
	}

	fmt.Println(string(output))
	return nil
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "clean":
			err := nettoyerConteneurs()
			if err != nil {
				fmt.Println("Erreur:", err)
				os.Exit(1)
			}
			return
		case "stop":
			err := arreterConteneurs()
			if err != nil {
				fmt.Println("Erreur:", err)
				os.Exit(1)
			}
			return
		}
	}

	conteneurs, err := listerConteneurs()
	if err != nil {
		fmt.Println("Erreur:", err)
		fmt.Println(" Vérifiez que le service Docker est bien lancé sur votre machine.")
		os.Exit(1)
	}

	fmt.Println("  DOCKMON - Gestionnaire de conteneurs ")
	fmt.Printf("Nombre total de conteneurs : %d\n\n", len(conteneurs))

	conteneursArretes := 0

	for _, c := range conteneurs {
		statutVisuel := "[RUNNING]"
		if strings.HasPrefix(c.Status, "Exited") {
			statutVisuel = "[EXITED] "
			conteneursArretes++
		}

		fmt.Printf("%s %-20s | Image: %-20s | Statut: %s\n",
			statutVisuel,
			c.Names,
			c.Image,
			c.Status,
		)
	}

	if conteneursArretes > 0 {
		fmt.Printf("\n %d conteneur(s) arrêté(s) détecté(s). Tapez 'go run main.go clean' pour nettoyer.\n", conteneursArretes)
	}
}

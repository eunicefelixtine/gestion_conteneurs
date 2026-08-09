# Dockmon

**Dockmon** est un outil en ligne de commande (CLI) permettant de lister et de nettoyer rapidement des conteneurs Docker sur une machine locale.

## Technologies utilisées

- **Go (Golang)** - Langage principal de l'application
- **Docker** - Runtime de conteneurisation inspecté par l'outil
- **Bibliothèque standard Go** - Aucun paquet tiers externe

## ⚙️ Fonctionnement

### Architecture

L'application est un programme Go unique (`main.go`) qui s'appuie sur l'interface en ligne de commande de Docker (`docker` CLI). Elle exécute des commandes Docker via le package standard `os/exec` et interprète leurs résultats.

### Modes de fonctionnement

L'application fonctionne selon deux modes, déterminés par l'argument passé en ligne de commande :

#### 1. Mode **liste** (par défaut) — `go run main.go`

Ce mode exécute les étapes suivantes :

1. **Récupération des conteneurs** : la commande `docker ps -a` est exécutée avec un format de sortie JSON (`--format "{{json .}}"`), ce qui renvoie une ligne JSON par conteneur (id, nom, image, statut, ports), qu'ils soient en cours d'exécution ou arrêtés.
2. **Décodage des données** : chaque ligne JSON est décodée vers une structure `Conteneur`, puis collectée dans une liste.
3. **Affichage** : l'outil affiche l'en-tête **DOCKMON - Gestionnaire de conteneurs**, le nombre total de conteneurs, puis pour chacun :
   - `[RUNNING]` si le conteneur est en cours d'exécution ;
   - `[EXITED]` si le conteneur est arrêté (statut commençant par `Exited`).
4. **Résumé** : si des conteneurs arrêtés sont détectés, un message invite à lancer le mode nettoyage.

#### 2. Mode **arrêt** — `go run main.go stop`

Ce mode arrête **tous les conteneurs en cours d'exécution** :

1. **Récupération des identifiants** : la commande `docker ps -q` renvoie l'ID de chaque conteneur actif.
2. **Arrêt** : la commande `docker stop <id1> <id2> ...` est exécutée pour les arrêter proprement.
3. Si aucun conteneur n'est actif, l'outil l'indique sans rien faire.

#### 3. Mode **nettoyage** — `go run main.go clean`

Ce mode exécute la commande `docker container prune -f`, qui supprime **tous les conteneurs arrêtés** (sans demande de confirmation). La sortie de la commande est ensuite affichée.

### Gestion des erreurs

- Si la commande Docker échoue (par exemple si le service Docker n'est pas lancé), une erreur est affichée et le programme se termine avec un code de sortie non nul.
- En mode liste, un message d'aide invite l'utilisateur à vérifier que le service Docker est bien démarré.

## 🚀 Utilisation

### Prérequis

- **Go** (version 1.18 ou supérieure)
- **Docker** installé et en cours d'exécution

### Installation

1. Cloner le dépôt :
   ```bash
   git clone [https://github.com/eunicefelixtine/gestion_contenerus.git](https://github.com/eunicefelixtine/gestion_contenerus.git)
   cd gestion_contenerus
   ```

### Lancer l'application

Lister tous les conteneurs :

```bash
go run main.go
```

Nettoyer les conteneurs arrêtés :

```bash
go run main.go clean
```

Arrêter tous les conteneurs en cours d'exécution :

```bash
go run main.go stop
```

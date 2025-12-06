package render_quests

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"verify-axie-bot-go/internal/types"
)

const htmlTemplate = `
<!DOCTYPE html>
<html lang="pt-br">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Missões</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        h1, h2, h3 { color: #333; }
        .container { max-width: 1200px; margin: auto; }
        .mission-set { display: flex; margin-bottom: 20px; padding: 15px; border: 2px solid #ccc; border-radius: 8px; background: #f8f8f8; }
        .mission { border: 1px solid #ddd; padding: 10px; margin: 5px 0; border-radius: 5px; background: #f9f9f9; }
        .completed { background: #c8e6c9 !important; }
		.advanced { background: #bbdefb; } 
		.master { background: #e1bee7; } 
        .button-container { margin-top: 10px; }
        .btn {
            padding: 10px 20px;
            font-size: 16px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            color: white;
            margin-right: 10px;
        }
        .btn-classic { background: #007bff; }
        .btn-classic:hover { background: #0056b3; }
        .btn-origin { background: #28a745; }
        .btn-origin:hover { background: #1e7e34; }
		.axie-card {
				border: 1px solid #ccc;
				padding: 10px;
				margin-bottom: 10px;
				border-radius: 10px;
				background: #f9f9f9;
				width: 200px;
		}
    </style>
</head>
<body>
    <div class="container">
        <h1>Lista de Missões</h1>

        {{range .}}
        <h2>Usuário ID: {{.ID}} - Perfil: {{.Profile.Profile}}</h2>
        <div class="mission-set">

            <div>
                <h3>Standard</h3>
                {{range .Standard}}
                <div class="mission {{if eq .Status "Complete"}}completed{{end}}">
                    <strong>{{.Title}}</strong> <br>
                    Status: {{.Status}} | Pontos: {{.Points}}
                </div>
                {{end}}
            </div>

            <div>
                <h3>Premier</h3>
                {{range .Premier}}
                <div class="mission 
					{{if eq .Status "Complete"}}completed{{end}}
					{{if eq .Tier "Advanced"}}advanced{{end}} 
					{{if eq .Tier "Master"}}master{{end}}"
				>
                    <strong>{{.Title}}</strong> <br>
                    Status: {{.Status}} | Pontos: {{.Points}}
                </div>
                {{end}}
            </div>

			<div>
                <h3>Axies</h3>
                {{range .Axies.Results}}
                <div class="axie-card">
					<strong>ID:</strong> {{.Id}} <br>
					<strong>Classe:</strong> {{.Class}} <br>
					<img src="{{.Image}}" alt="Axie {{.Id}}" width="50">
				</div>
                {{end}}
            </div>

            <div class="button-container">
                <button class="btn btn-classic" onclick="abrirSandboxie('{{.ID}}', 'classic')">Abrir Classic</button>
                <button class="btn btn-origin" onclick="abrirSandboxie('{{.ID}}', 'origin')">Abrir Origin</button>
            </div>

        </div>
        {{end}}
    </div>

    <script>
        function abrirSandboxie(id, tipo) {
            fetch('/abrir-sandboxie?id=' + id + '&tipo=' + tipo)
                .then(response => response.text())
                .then(data => console.log(data))
                .catch(error => console.error("Erro:", error));
        }
    </script>
</body>
</html>
`

func loadJSON(filename string) ([]types.UserQuestData, error) {
	var data []types.UserQuestData
	file, err := os.ReadFile(filename)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(file, &data)
	return data, err
}

func handler(w http.ResponseWriter, r *http.Request) {
	data, err := loadJSON("quests.json")
	if err != nil {
		http.Error(w, "Erro ao carregar JSON", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.New("pagina").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Erro ao gerar página", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func abrirSandboxieHandler(w http.ResponseWriter, r *http.Request) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	sandboxExe := os.Getenv("SANDBOX_EXE")
	axieClassicExe := os.Getenv("AXIE_CLASSIC_EXE")
	axieOriginsExe := os.Getenv("AXIE_ORIGINS_EXE")

	id := r.URL.Query().Get("id")
	tipo := r.URL.Query().Get("tipo")

	if id == "" || tipo == "" {
		http.Error(w, "Parâmetros inválidos", http.StatusBadRequest)
		return
	}

	var caminhoJogo string
	var cmd *exec.Cmd

	switch tipo {
	case "classic":
		caminhoJogo = axieClassicExe
		cmd = exec.Command(sandboxExe, "/box:"+id+"a", caminhoJogo)
	case "origin":
		caminhoJogo = axieOriginsExe
		cmd = exec.Command(sandboxExe, "/box:"+id, caminhoJogo)
	default:
		http.Error(w, "Tipo inválido", http.StatusBadRequest)
		return
	}

	err = cmd.Start()
	if err != nil {
		http.Error(w, "Erro ao abrir o Sandboxie", http.StatusInternalServerError)
		fmt.Println("Erro ao abrir o Sandboxie:", err)
		return
	}

	fmt.Fprintf(w, "Sandboxie iniciado para ID %s (%s)", id, tipo)
}

func Run() error {
	http.HandleFunc("/", handler)
	http.HandleFunc("/abrir-sandboxie", abrirSandboxieHandler)

	fmt.Println("Servidor rodando em http://localhost:8001")
	return http.ListenAndServe(":8001", nil)
}

# React Frontend

## Português (PT-BR)

### Sobre

Aplicação frontend desenvolvida em React que consome a API Golang para exibir personalidades.

### Pré-requisitos

- Node.js (versão 14 ou superior)
- npm ou yarn

### Como Executar

1. Navegue até o diretório react:
   ```bash
   cd react
   ```

2. Instale as dependências:
   ```bash
   npm install
   ```

3. Execute a aplicação em modo de desenvolvimento:
   ```bash
   npm start
   ```

4. A aplicação estará disponível em `http://localhost:3000`

### Comandos Disponíveis

No diretório do projeto, você pode executar:

```bash
# Iniciar servidor de desenvolvimento
npm start

# Build para produção
npm run build

# Rodar testes
npm test

# Eject do Create React App
npm run eject
```

### Configuração da API

O frontend se conecta à API Golang em `http://localhost:8000`. Certifique-se de que a API esteja rodando antes de iniciar o frontend.

### Estrutura de Arquivos

```
react/
├── public/              # arquivos estáticos
├── src/
│   ├── components/      # componentes React
│   ├── App.js           # componente principal
│   ├── App.css          # estilos do App
│   ├── index.js         # ponto de entrada
│   └── index.css        # estilos globais
├── package.json         # dependências e scripts
└── README.md            # esta documentação
```

---

## English (EN)

### About

Frontend application developed in React that consumes the Golang API to display personalities.

### Prerequisites

- Node.js (version 14 or higher)
- npm or yarn

### How to Run

1. Navigate to the react directory:
   ```bash
   cd react
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Run the application in development mode:
   ```bash
   npm start
   ```

4. The application will be available at `http://localhost:3000`

### Available Scripts

In the project directory, you can run:

```bash
# Start development server
npm start

# Build for production
npm run build

# Run tests
npm test

# Eject from Create React App
npm run eject
```

### API Configuration

The frontend connects to the Golang API at `http://localhost:8000`. Make sure the API is running before starting the frontend.

### File Structure

```
react/
├── public/              # static files
├── src/
│   ├── components/      # React components
│   ├── App.js           # main component
│   ├── App.css          # App styles
│   ├── index.js         # entry point
│   └── index.css        # global styles
├── package.json         # dependencies and scripts
└── README.md            # this documentation
```

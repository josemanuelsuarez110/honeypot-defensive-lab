package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"
)

// LogEvent representa un intento de conexión o interacción capturada
type LogEvent struct {
	Timestamp  string `json:"timestamp"`
	RemoteIP   string `json:"remote_ip"`
	Port       int    `json:"port"`
	Service    string `json:"service"`
	Data       string `json:"data"`
	UserAgent  string `json:"user_agent,omitempty"`
}

func main() {
	// Puertos simulados (Usamos >1024 para evitar requerir privilegios de Admin en Windows durante pruebas)
	ports := map[int]string{
		2222: "SSH",
		8080: "HTTP",
		8443: "HTTPS (Admin Panel)",
	}

	fmt.Println("🚀 Honeypot Lab Activado - Monitoreo Defensivo en Ejecución...")
	fmt.Println("----------------------------------------------------------")

	for port, service := range ports {
		go startListener(port, service)
	}

	// Mantener el programa vivo
	select {}
}

func startListener(port int, service string) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("❌ Error iniciando listener en puerto %d: %v", port, err)
	}
	defer listener.Close()

	fmt.Printf("[+] Escuchando en %s (Simulando %s)\n", addr, service)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[-] Error aceptando conexión en puerto %d: %v", port, err)
			continue
		}

		go handleConnection(conn, port, service)
	}
}

func handleConnection(conn net.Conn, port int, service string) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	timestamp := time.Now().Format(time.RFC3339)

	log.Printf("⚠️ INTENTO DETECTADO: [%s] IP: %s -> Puerto %d (%s)", timestamp, remoteAddr, port, service)

	// Simulación de Banner/Handshake
	if service == "SSH" {
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		fmt.Fprintf(conn, "SSH-2.0-OpenSSH_8.2p1 Ubuntu-4ubuntu0.1\r\n")
		
		buf := make(chan string)
		go func() {
			b := make([]byte, 1024)
			n, _ := conn.Read(b)
			buf <- string(b[:n])
		}()

		select {
		case data := <-buf:
			log.Printf("🔑 Credenciales/Data intentada (SSH): %s", data)
		case <-time.After(2 * time.Second):
			log.Printf("⏱ Timeout SSH esperado de %s", remoteAddr)
		}
	} else if service == "HTTP" || service == "HTTPS (Admin Panel)" {
		fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html\r\n\r\n<h1>Panel de Administracion</h1><form method='POST'><input type='text' name='user'><input type='password' name='pass'><input type='submit'></form>")
		
		b := make([]byte, 1024)
		n, _ := conn.Read(b)
		log.Printf("🌐 HTTP Headers/Audit: %s", string(b[:n]))
	}
}

// SaveToSandbox calcula el hash y guarda el archivo sospechoso
func SaveToSandbox(r io.Reader, filename string) (string, error) {
	sandboxPath := "./sandbox"
	if _, err := os.Stat(sandboxPath); os.IsNotExist(err) {
		os.Mkdir(sandboxPath, 0755)
	}

	destPath := filepath.Join(sandboxPath, filename)
	f, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	multiWriter := io.MultiWriter(f, hasher)

	if _, err := io.Copy(multiWriter, r); err != nil {
		return "", err
	}

	hash := hex.EncodeToString(hasher.Sum(nil))
	log.Printf("📦 ARCHIVO CAPTURADO: %s | SHA-256: %s", filename, hash)
	
	return hash, nil
}

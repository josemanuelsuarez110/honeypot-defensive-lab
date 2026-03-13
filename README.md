# 🎯 Honeypot Defensive Lab: Deception & Forensics

Un Honeypot de grado profesional diseñado para laboratorios de ciberseguridad, especializado en la detección de intrusos y análisis de malware mediante firmas SHA-256.

## 🚀 Arquitectura
- **Backend (Go):** Un simulador de alta eficiencia (Zero-Latency) que emula banners de SSH y paneles administrativos web. Utiliza Goroutines para el procesamiento asíncrono.
- **Analizador Forense (Python):** Escanea automáticamente la zona de cuarentena (`sandbox`), genera hashes SHA-256 y los compara contra una base de datos local de amenazas (Indicators of Compromise).

## 📁 Estructura del Proyecto
- `main.go`: Servidor de escucha concurrente y motor de captura.
- `forensics.py`: Script de análisis forense post-incidente.
- `/sandbox`: Directorio aislado para almacenamiento de muestras capturadas.

## 🛠️ Instalación y Uso (Kali Linux)

1. **Compilar el Honeypot:**
   ```bash
   go build -o honeypot main.go
   ```

2. **Ejecutar el Sistema:**
   ```bash
   sudo ./honeypot
   ```

3. **Ejecutar Análisis Forense:**
   ```bash
   python3 forensics.py
   ```

## 🛡️ Características de Seguridad
- **Aislamiento:** Captura automática de archivos sospechosos en cuarentena.
- **Firma Digital:** Generación de SHA-256 en tiempo real.
- **Engaño (Deception):** Banners realistas de servicios comunes para atraer atacantes.

---
*Aviso Legal: Herramienta diseñada exclusivamente para fines educativos y de investigación en entornos controlados.*

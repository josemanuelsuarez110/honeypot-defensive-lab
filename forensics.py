import hashlib
import sys
import os

# Base de datos local de amenazas conocida (Simulación para el laboratorio)
IOC_DATABASE = {
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855": "Muestra_Vacia_O_Dummy",
    "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce": "Web_Shell_PHP_Nasty",
    "5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8": "Credential_Stealer_Log",
    "f2ca1bb6c7e907d06dafe4687e579fce76b3776e21e544fb47c0936056379f64": "Test_EICAR_Simulated"
}

def analyze_sandbox(directory="./sandbox"):
    print("\n" + "="*50)
    print("      🔍 ANALIZADOR FORENSE DE AMENAZAS 🔍")
    print("="*50)
    
    if not os.path.exists(directory):
        print(f"[-] El directorio {directory} no existe.")
        return

    files = [f for f in os.listdir(directory) if os.path.isfile(os.path.join(directory, f))]
    
    if not files:
        print("[*] No se encontraron muestras en la zona de cuarentena.")
        return

    print(f"[*] Analizando {len(files)} muestras capturadas...")
    
    for filename in files:
        filepath = os.path.join(directory, filename)
        sha256_hash = calculate_sha256(filepath)
        
        print(f"\n📄 Archivo: {filename}")
        print(f"   Fingerprint: {sha256_hash}")
        
        result = IOC_DATABASE.get(sha256_hash)
        if result:
            print(f"   🚨 CLASIFICACIÓN: [CRÍTICO] - {result}")
        else:
            print(f"   ✅ Estatus: Sin coincidencias en DB de firmas conocidas.")

def calculate_sha256(filepath):
    sha256_hash = hashlib.sha256()
    with open(filepath, "rb") as f:
        for byte_block in iter(lambda: f.read(4096), b""):
            sha256_hash.update(byte_block)
    return sha256_hash.hexdigest()

if __name__ == "__main__":
    analyze_sandbox()

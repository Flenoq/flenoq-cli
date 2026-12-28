# Flenoq CLI
- Cliente independiente: solo HTTP contra la API pública, sin imports del servidor.
- No guardar tokens en archivos ni logs; usar el keyring del sistema.
- Probar OAuth PKCE, aislamiento de perfiles y errores de red.
- Ejecutar go test -race ./... y go vet ./...; no publicar ni hacer push sin autorización.
- Responder en español, código e identificadores en inglés.

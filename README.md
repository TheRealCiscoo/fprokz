<h1 align="center">FpR0kz - Forward Proxy</h1>

<p align="center">Un forward proxy escrito en <b>Golang</b> para tunelizar comunicaciones entre un servidor y otro a través de <b>TCP</b>.</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Proxy%20Server-4F46E5?style=for-the-badge&logo=nginx&logoColor=white" alt="Proxy Server" />
  <img src="https://img.shields.io/badge/TCP%2FIP-0EA5E9?style=for-the-badge&logo=cisco&logoColor=white" alt="TCP/IP" />
</p>

## Compilación
```bash
$ git clone https://github.com/TheRealCiscoo/fprokz

$ go build -ldflags="-s -w" -o .\builds\fprokz.exe .\main.go
```

## Uso
### Inicialización del servidor
```bash
# .\fprokz.exe -lh <LISTENER-IP> -lp <LISTENER-PORT> -rh <DESTINATION-IP> -rp <DESTINATION-PORT>

$ .\fprokz.exe -lh 192.168.23.33 -lp 8080 -rh 10.10.10.140 -rp 8081
```
### Prueba de funcionamiento
```bash
$ curl -X GET http://192.168.23.33:8080/
```

## Contáctame

- LinkedIn - [Francisco De Jesús](https://www.linkedin.com/in/franciscopauldejesus/)
- Github - [TheRealCiscoo](https://github.com/TheRealCiscoo)


## License

La licencia del proyecto es [MIT licensed](https://github.com/TheRealCiscoo/fprokz/blob/main/LICENSE).

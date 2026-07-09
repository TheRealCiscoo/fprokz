package main

import (
	"errors"
	"io"
	"log"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ProxyConfig struct {
	lhost string
	lport int
	rhost string
	rport int
	proto string
}

func echo(lconn net.Conn, proxyConfig *ProxyConfig) {

	defer lconn.Close()

	rtargetAddr := proxyConfig.rhost + ":" + strconv.Itoa(proxyConfig.rport)
	rconn, err := net.Dial(proxyConfig.proto, rtargetAddr)

	if err != nil {
		log.Fatalf("Unable to start connection with %s", rtargetAddr)
		panic(err)
	}
	log.Printf("Connection started to %s", rtargetAddr)

	defer rconn.Close()

	go func() {
		if _, err := io.Copy(rconn, lconn); err != nil {
			return
		}
	}()

	if _, err := io.Copy(lconn, rconn); err != nil {
		return
	}

}

func getConfigParams(params []string) (ProxyConfig, error) {

	if !slices.Contains(params, "-lh") {
		return ProxyConfig{}, errors.New("Listener host (-lh) is missing")
	}

	if !slices.Contains(params, "-lp") {
		return ProxyConfig{}, errors.New("Listener port (-lp) is missing")
	}

	if !slices.Contains(params, "-rh") {
		return ProxyConfig{}, errors.New("Remote host (-rh) is missing")
	}

	if !slices.Contains(params, "-rp") {
		return ProxyConfig{}, errors.New("Remote port (-rp) is missing")
	}

	if len(params) <= slices.Index(params, "lh")+1 {
		return ProxyConfig{}, errors.New("Value for listener host (-lh) param is missing")
	} else if strings.HasPrefix(params[slices.Index(params, "lh")+1], "-") {
		return ProxyConfig{}, errors.New("Value for listener host (-lh) param is missing")
	}

	if len(params) <= slices.Index(params, "lp")+1 {
		return ProxyConfig{}, errors.New("Value for listener port (-lp) param is missing")
	} else if strings.HasPrefix(params[slices.Index(params, "lh")+1], "-") {
		return ProxyConfig{}, errors.New("Value for listener port (-lp) param is missing")
	}

	if len(params) <= slices.Index(params, "rh")+1 {
		return ProxyConfig{}, errors.New("Value for remote host (-rh) param is missing")
	} else if strings.HasPrefix(params[slices.Index(params, "lh")+1], "-") {
		return ProxyConfig{}, errors.New("Value for remote host (-rh) param is missing")
	}

	if len(params) <= slices.Index(params, "rp")+1 {
		return ProxyConfig{}, errors.New("Value for remote port (-rp) param is missing")
	} else if strings.HasPrefix(params[slices.Index(params, "lh")+1], "-") {
		return ProxyConfig{}, errors.New("Value for remote port (-rp) param is missing")
	}

	lhost := params[slices.Index(params, "-lh")+1]
	lport, err := strconv.Atoi(params[slices.Index(params, "-lp")+1])
	if err != nil {
		return ProxyConfig{}, errors.New("errol")
	}
	rhost := params[slices.Index(params, "-rh")+1]
	rport, err := strconv.Atoi(params[slices.Index(params, "-rp")+1])
	if err != nil {
		return ProxyConfig{}, err
	}

	return ProxyConfig{
		lhost: lhost,
		lport: lport,
		rhost: rhost,
		rport: rport,
		proto: "tcp",
	}, nil

}

func main() {

	proxyConfig, err := getConfigParams(os.Args)
	if err != nil {
		panic(err)
	}

	listenAddr := proxyConfig.lhost + ":" + strconv.Itoa(proxyConfig.lport)
	listener, err := net.Listen(proxyConfig.proto, listenAddr)
	if err != nil {
		log.Fatalf("Unable to start server")
		return
	}
	log.Printf("Server started on %s", listenAddr)

	for {
		lconn, err := listener.Accept()
		clientIp := lconn.RemoteAddr()
		if err != nil {
			log.Fatalf("Connection refused from client %s", clientIp.String())
		}
		log.Printf("Client connected from %s", lconn.RemoteAddr().String())

		go echo(lconn, &proxyConfig)
	}

}

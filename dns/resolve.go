package dns

import (
	"math/rand/v2"
	"net"
)

func Resolve(name string) (net.IP, error) {
	steps := 0
	return resolve(name, &steps)
}

func resolve(name string, steps *int) (net.IP, error) {
	servers := []string{RootServer}
	for *steps < MaxSteps {
		*steps++
		m, err := ask(servers, name)
		if err != nil {
			return nil, err
		}
		if m.Header.RCode() == 3 {
			return nil, ErrNameNotFound
		}
		if ip := m.AnswerIP(); ip != nil {
			return ip, nil
		}
		if target := m.CNAME(); target != "" {
			name, servers = target, []string{RootServer}
			continue
		}
		if ips := m.GlueIPs(); len(ips) > 0 {
			servers = servers[:0]
			for _, ip := range ips {
				servers = append(servers, ip.String())
			}
			continue
		}

		ip, err := resolveNS(m, steps)
		if err != nil {
			return nil, err
		}
		servers = []string{ip.String()}
	}
	return nil, ErrTooManySteps
}

func resolveNS(m Message, steps *int) (net.IP, error) {
	lastErr := ErrNoGlue

	for _, ns := range m.Authority {
		if ns.Type != TypeNS {
			continue
		}
		ip, err := resolve(ns.Target, steps)
		if err == nil {
			return ip, nil
		}
		lastErr = err
	}

	return nil, lastErr
}

func ask(servers []string, name string) (Message, error) {
	var lastErr error
	for _, server := range servers {
		query := BuildQuery(uint16(rand.Uint32()), name)
		reply, err := SendQuery(server+":53", query)
		if err != nil {
			lastErr = err // timeout or bad reply: try the next one
			continue
		}
		return ParseMessage(reply)
	}
	return Message{}, lastErr
}

func (m Message) AnswerIP() net.IP {
	for _, r := range m.Answers {
		if r.Type == TypeA && len(r.Data) == 4 {
			return net.IP(r.Data)
		}
	}
	return nil
}

func (m Message) CNAME() string {
	for _, r := range m.Answers {
		if r.Type == TypeCNAME {
			return r.Target
		}
	}
	return ""
}

func (m Message) GlueIPs() []net.IP {
	var ips []net.IP
	for _, ns := range m.Authority {
		if ns.Type != TypeNS {
			continue
		}
		for _, r := range m.Additional {
			if r.Type == TypeA && len(r.Data) == 4 && r.Name == ns.Target {
				ips = append(ips, net.IP(r.Data))
			}
		}
	}
	return ips
}

package mp

import (
	"context"
	"errors"
	"os"
	"path"

	"github.com/stalwartgiraffe/bldr/file"
)

type host struct {
	home          string
	publicKeyName string
	keyPubFP      string
	keyPub        string
}

// readHostPublicKey reads in the hosts public key
func (h *host) readPublicKey(ctx context.Context) error {
	h.home = os.Getenv("HOME")
	if h.home == "" {
		return errHomeNotSet
	}
	h.keyPubFP = path.Join(h.home, ".ssh", h.publicKeyName)

	var err error
	fv := file.NewView("")
	h.keyPub, err = fv.ReadFile(h.keyPubFP)
	return err
}

var errHomeNotSet = errors.New("The home environment variable is not set on host.")

/*
func (g *guest) addHostKey(ctx context.Context) error {
	mg.CtxDeps(ctx,
		g.fetchAuthKeys,
		g.readHostPublicKey,
	)
	authKeysFP := fmt.Sprintf("/home/%s/.ssh/authorized_keys", g.user)
	if strings.Contains(g.authKeysTxt, g.host.keyPub) {
		log.Printf("KVM %s contains the hosts public key", authKeysFP)
		return nil
	}

	// append host public key to guest authorized_keys
	_, err := execBashf(
		g.name,
		"echo '%s' >> '%s'",
		g.host.keyPub,
		authKeysFP,
	)
	if err != nil {
		return err
	}
	log.Printf("Append host public key to %s", authKeysFP)

	// TODO first test the mode in a deps
	// ensure authorized_keys is rw in the case of a new file
	_, err = execBashf(
		g.name,
		"chmod 600 '%s'",
		authKeysFP,
	)
	if err != nil {
		return err
	}
	log.Printf("Chmod set user rw on %s", authKeysFP)
	return nil
}
*/

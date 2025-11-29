package digitalocean

import (
	"context"
	"fmt"

	"github.com/digitalocean/godo"
	"golang.org/x/oauth2"

	"github.com/enlabs-org/dossh/internal/config"
)

type tokenSource struct {
	AccessToken string
}

func (t *tokenSource) Token() (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: t.AccessToken}, nil
}

// SyncDroplets stáhne seznam dropletů pro daný context a vrátí nový Context
// (APIToken vyplní volající).
func SyncDroplets(ctxCfg config.Context) (config.Context, error) {
	if ctxCfg.APIToken == "" {
		return config.Context{}, fmt.Errorf("APIToken není nastaven")
	}

	oauthClient := oauth2.NewClient(context.Background(), &tokenSource{AccessToken: ctxCfg.APIToken})
	client := godo.NewClient(oauthClient)

	allDroplets := []godo.Droplet{}
	opt := &godo.ListOptions{Page: 1, PerPage: 200}

	for {
		droplets, resp, err := client.Droplets.List(context.Background(), opt)
		if err != nil {
			return config.Context{}, fmt.Errorf("nemohu získat seznam dropletů: %w", err)
		}

		allDroplets = append(allDroplets, droplets...)

		if resp.Links == nil || resp.Links.IsLastPage() {
			break
		}

		page, err := resp.Links.CurrentPage()
		if err != nil {
			break
		}
		opt.Page = page + 1
	}

	newCtx := config.Context{
		APIToken: ctxCfg.APIToken,
		Droplets: []config.Droplet{},
	}

	for _, d := range allDroplets {
		var ip string
		for _, n := range d.Networks.V4 {
			if n.Type == "public" {
				ip = n.IPAddress
				break
			}
		}
		if ip == "" {
			continue
		}

		newCtx.Droplets = append(newCtx.Droplets, config.Droplet{
			Name: d.Name,
			IP:   ip,
			User: "root",
		})
	}

	return newCtx, nil
}

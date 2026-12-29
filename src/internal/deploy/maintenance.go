// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package deploy

import (
	"context"
	"strings"

	"github.com/shinsenter/muken/internal/remote"
	"github.com/shinsenter/muken/internal/ui"
)

// defaultMaintenancePage is shown when muken.yaml has no maintenance.page.
const defaultMaintenancePage = `<!doctype html><meta charset=utf-8><title>Maintenance</title><body style="font:16px system-ui;text-align:center;padding:4rem"><h1>Back soon</h1><p>We are updating this site.</p>`

// maintenanceConf answers every request with 503 and the page from the mounted folder.
const maintenanceConf = `server { listen 80; error_page 503 /maintenance.html; location = /maintenance.html { internal; root /usr/share/nginx/html; } location / { return 503; } }`

// maintenanceDir holds maintenance.html on the server. The container mounts the folder,
// so a second `maintenance on` with another page needs no new container.
const maintenanceDir = Base + "/maintenance"

// Maintenance sends every visitor a 503 page, or puts the app back. An empty page means the built-in one.
func (e *Engine) Maintenance(ctx context.Context, on bool, page []byte) error {
	if err := e.lock(ctx); err != nil {
		return err
	}
	defer e.unlock()
	if on {
		return e.maintenanceOn(ctx, page)
	}
	return e.maintenanceOff(ctx)
}

func (e *Engine) maintenanceOn(ctx context.Context, page []byte) error {
	if len(page) == 0 {
		page = []byte(defaultMaintenancePage)
	}
	if _, err := e.R.Run(ctx, "mkdir -p "+quote(maintenanceDir)); err != nil {
		return ui.Wrap(err, "", "cannot create %s", maintenanceDir)
	}
	if err := remote.Upload(ctx, e.R, maintenanceDir+"/maintenance.html", page, "644"); err != nil {
		return ui.Wrap(err, "", "cannot upload the maintenance page")
	}
	script := quote("printf '%s' " + quote(maintenanceConf) + " > /etc/nginx/conf.d/default.conf && exec nginx -g 'daemon off;'")
	cmd := "docker inspect muken-maintenance >/dev/null 2>&1 || docker run -d --name muken-maintenance --network muken --restart unless-stopped -v " + quote(maintenanceDir) + ":/usr/share/nginx/html:ro --entrypoint sh nginx:alpine -c " + script + " >/dev/null"
	if _, err := e.R.Run(ctx, cmd); err != nil {
		return ui.Wrap(err, "", "cannot start the maintenance page")
	}
	secure := e.Cfg.TLS != "none" && len(e.Cfg.Domains) > 0
	route := renderRoute("muken-"+e.Cfg.App, hostRule(e.Cfg.Domains), secure, 80, []string{"muken-maintenance"})
	return remote.Upload(ctx, e.R, e.routeFile(), []byte(route), "644")
}

func (e *Engine) maintenanceActive(ctx context.Context) bool {
	out, _ := e.R.Run(ctx, "docker ps -q --filter "+quote("name=^muken-maintenance$"))
	return strings.TrimSpace(out) != ""
}

// endMaintenance removes the maintenance container after traffic moved to the new release.
func (e *Engine) endMaintenance(ctx context.Context) {
	if !e.maintenanceActive(ctx) {
		return
	}
	e.UI.Step("Turning maintenance off")
	if _, err := e.R.Run(ctx, "docker rm -f muken-maintenance >/dev/null 2>&1"); err != nil {
		e.UI.Finish(false)
		e.UI.Warn("could not remove the maintenance container: %v", err)
	}
}

func (e *Engine) maintenanceOff(ctx context.Context) error {
	state, err := e.readState(ctx)
	if err != nil {
		return err
	}
	all, err := e.containers(ctx)
	if err != nil {
		return err
	}
	web := webContainerNames(containersOfRelease(all, state.Release))
	if len(web) == 0 {
		return ui.Errf("run `muken deploy`", "there is no running release to put back")
	}
	if err := remote.Upload(ctx, e.R, e.routeFile(), []byte(RenderRoute(e.Cfg, web)), "644"); err != nil {
		return err
	}
	_, _ = e.R.Run(ctx, "docker rm -f muken-maintenance >/dev/null 2>&1")
	return nil
}

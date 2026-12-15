package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"github.com/tayfunerbilen/servera/internal/protocol"
)

// LabelKind value of connection poolers (ADR 0062).
const kindPooler = "pooler"

// poolerHash covers the pooler's own settings and the database container it lives beside: a
// container that joins another's network namespace keeps the namespace it joined, so it is created
// again whenever the database container is new or has restarted (and has a new namespace).
func poolerHash(p protocol.Pooler, dbID, dbStarted string) string {
	raw, _ := json.Marshal([]any{p, dbID, dbStarted})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:12])
}

// applyPoolers converges the connection poolers to the desired list. A pooler whose database is
// not running is removed until it is.
func (r *Runtime) applyPoolers(ctx context.Context, poolers []protocol.Pooler) error {
	res, err := r.docker.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: client.Filters{}.Add("label", LabelManaged+"=true").Add("label", LabelKind+"="+kindPooler),
	})
	if err != nil {
		return err
	}
	existing := map[string]container.Summary{}
	for _, c := range res.Items {
		existing[strings.TrimPrefix(c.Names[0], "/")] = c
	}
	var errs []error
	want := map[string]bool{}
	for _, p := range poolers {
		insp, err := r.docker.ContainerInspect(ctx, p.Workload, client.ContainerInspectOptions{})
		if err != nil || insp.Container.State == nil || !insp.Container.State.Running {
			continue // removed below; back once the database runs
		}
		want[p.Name] = true
		hash := poolerHash(p, insp.Container.ID, insp.Container.State.StartedAt)
		if cur, ok := existing[p.Name]; ok {
			if cur.Labels[LabelConfigHash] == hash && cur.State == container.StateRunning {
				continue
			}
			_ = r.removeContainer(ctx, cur.ID, 5)
		}
		if err := r.ensureImage(ctx, p.Image); err != nil {
			errs = append(errs, fmt.Errorf("pooler %s: %w", p.Name, err))
			continue
		}
		env := make([]string, 0, len(p.Env))
		for k, v := range p.Env {
			env = append(env, k+"="+v)
		}
		cfg := &container.Config{
			Entrypoint: []string{"sh", "-c", p.Command},
			Env:        env,
			User:       p.User,
			Labels: map[string]string{LabelManaged: "true", LabelKind: kindPooler, LabelConfigHash: hash,
				"dev.servera.pooler.of": p.Workload},
		}
		hostCfg := &container.HostConfig{
			NetworkMode:    container.NetworkMode("container:" + insp.Container.ID),
			RestartPolicy:  container.RestartPolicy{Name: container.RestartPolicyUnlessStopped},
			SecurityOpt:    []string{"no-new-privileges:true"},
			CapDrop:        []string{"ALL"},
			ReadonlyRootfs: true,
			Tmpfs:          map[string]string{"/tmp": "rw,nosuid,nodev,size=4m"},
			LogConfig:      container.LogConfig{Type: "json-file", Config: map[string]string{"max-size": "10m", "max-file": "2"}},
		}
		if p.MemoryMB > 0 {
			hostCfg.Resources.Memory = int64(p.MemoryMB) << 20
		}
		created, err := r.docker.ContainerCreate(ctx, client.ContainerCreateOptions{Name: p.Name, Image: p.Image, Config: cfg, HostConfig: hostCfg})
		if err != nil {
			errs = append(errs, fmt.Errorf("pooler %s: %w", p.Name, err))
			continue
		}
		if _, err := r.docker.ContainerStart(ctx, created.ID, client.ContainerStartOptions{}); err != nil {
			errs = append(errs, fmt.Errorf("pooler %s: %w", p.Name, err))
		}
	}
	for name, c := range existing {
		if !want[name] {
			_ = r.removeContainer(ctx, c.ID, 5)
		}
	}
	return errors.Join(errs...)
}

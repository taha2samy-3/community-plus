package collectorfleet

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func (s *service) ExportSettings(ctx context.Context, orgID valuer.UUID, signal string) (*collectorfleettypes.SettingsExport, error) {
	if signal != "" {
		if err := collectorfleettypes.ValidatePipelineSignal(signal); err != nil {
			return nil, err
		}
	}
	var file *collectorfleettypes.SettingsFile
	// One transaction, so that a pipeline cannot name a cluster that was added in between.
	if err := s.store.RunInTx(ctx, func(ctx context.Context) error {
		var err error
		file, err = s.currentSettings(ctx, orgID, signal)
		return err
	}); err != nil {
		return nil, err
	}
	if err := file.Validate(); err != nil {
		return nil, err
	}
	encoded, err := file.ToYAML()
	if err != nil {
		return nil, err
	}
	if len(encoded) > collectorfleettypes.MaxSettingsFileSize {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the settings are larger than %d MB, so they could not be imported again: export the pipelines of each signal instead", collectorfleettypes.MaxSettingsFileSize>>20)
	}
	return &collectorfleettypes.SettingsExport{YAML: encoded}, nil
}

func (s *service) currentSettings(ctx context.Context, orgID valuer.UUID, signal string) (*collectorfleettypes.SettingsFile, error) {
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	pipelines, err := s.store.ListPipelines(ctx, orgID, signal)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(clusters))
	known := make(map[string]struct{}, len(clusters))
	for _, cluster := range clusters {
		names[cluster.ID.StringValue()] = cluster.Name
		known[cluster.ID.StringValue()] = struct{}{}
	}

	var file collectorfleettypes.SettingsFile
	for _, pipeline := range pipelines {
		view, err := pipeline.ToGettable(nil, known)
		if err != nil {
			return nil, err
		}
		// A pipeline whose clusters were all deleted runs nowhere.
		enabled := view.Enabled && (view.AllClusters || len(view.ClusterIDs) > 0 || len(view.LabelSelector) > 0)
		file.Pipelines = append(file.Pipelines, collectorfleettypes.SettingsPipeline{
			Signal:        view.Signal,
			Name:          view.Name,
			Description:   view.Description,
			Enabled:       &enabled,
			AllClusters:   view.AllClusters,
			Clusters:      clusterNames(view.ClusterIDs, names),
			LabelSelector: view.LabelSelector,
			PipelineSpec:  view.PipelineSpec,
		})
	}
	if signal == "" {
		for _, cluster := range clusters {
			var destCfg collectorfleettypes.DestinationConfig
			if cluster.DestinationConfig != nil {
				destCfg = *cluster.DestinationConfig
			}
			if destCfg.Protocol == collectorfleettypes.DestinationProtocolHTTP {
				destCfg.Protocol = ""
			}
			if destCfg.Compression == collectorfleettypes.CompressionGzip {
				destCfg.Compression = ""
			}
			destCfg.Headers = nil
			extras := make([]collectorfleettypes.ExtraDestination, 0, len(cluster.ExtraDestinations))
			for _, extra := range cluster.ExtraDestinations {
				extra.Headers = nil
				extras = append(extras, extra)
			}
			rules := make([]collectorfleettypes.RoutingRule, 0, len(cluster.RoutingRules))
			rules = append(rules, cluster.RoutingRules...)
			sc := collectorfleettypes.SettingsCluster{
				Name:              cluster.Name,
				DataEndpoint:      cluster.DataEndpoint,
				Labels:            cluster.Labels,
				DestinationConfig: &destCfg,
				ExtraDestinations: &extras,
				RoutingRules:      &rules,
			}
			file.Clusters = append(file.Clusters, sc)
		}
		if err := s.exportSources(ctx, orgID, names, &file); err != nil {
			return nil, err
		}
	}
	sortSettings(&file)
	return &file, nil
}

// sortSettings makes two exports of the same settings equal. Pipelines keep the order in
// which they run within their signal.
func sortSettings(file *collectorfleettypes.SettingsFile) {
	slices.SortFunc(file.Clusters, func(a, b collectorfleettypes.SettingsCluster) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(file.Secrets, func(a, b collectorfleettypes.SettingsSecret) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(file.Sources, func(a, b collectorfleettypes.SettingsSource) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortStableFunc(file.Pipelines, func(a, b collectorfleettypes.SettingsPipeline) int { return cmp.Compare(a.Signal, b.Signal) })
}

// exportSources adds the sources, and the secrets that they use without their values.
func (s *service) exportSources(ctx context.Context, orgID valuer.UUID, names map[string]string, file *collectorfleettypes.SettingsFile) error {
	sources, links, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return err
	}
	for _, source := range sources {
		spec, err := decodeSourceSpec(source)
		if err != nil {
			return err
		}
		var namedOverrides map[string]collectorfleettypes.SourceClusterOverride
		for cid, ov := range source.ClusterOverrides {
			if cname, ok := names[cid]; ok && !ov.IsEmpty() {
				if namedOverrides == nil {
					namedOverrides = map[string]collectorfleettypes.SourceClusterOverride{}
				}
				namedOverrides[cname] = ov
			}
		}
		file.Sources = append(file.Sources, collectorfleettypes.SettingsSource{
			Name:             source.Name,
			Kind:             source.Kind,
			Enabled:          &source.Enabled,
			Clusters:         clusterNames(links[source.ID.StringValue()], names),
			ClusterOverrides: namedOverrides,
			Spec:             spec,
		})
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return err
	}
	used := sourcesBySecretFile(sources, secrets)
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return err
	}
	for file, labels := range clustersBySecretFile(clusters, secrets) {
		used[file] = append(used[file], labels...)
	}
	for _, secret := range secrets {
		if len(used[secret.FileName]) > 0 {
			file.Secrets = append(file.Secrets, collectorfleettypes.SettingsSecret{
				Name: secret.Name, Kind: secret.Kind, FileName: secret.FileName,
			})
		}
	}
	return nil
}

func clusterNames(ids []string, names map[string]string) []string {
	var out []string
	for _, id := range ids {
		if name, ok := names[id]; ok {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func decodeSourceSpec(source collectorfleettypes.CollectorSource) (collectorfleettypes.SourceSpec, error) {
	var spec collectorfleettypes.SourceSpec
	if err := json.Unmarshal([]byte(source.Spec), &spec); err != nil {
		return spec, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode source spec for %q", source.Name)
	}
	return spec, nil
}

// ImportSettings adds what the file has and this organization does not, and changes what has
// the same name. It deletes nothing, and collectors get nothing until their cluster is applied.
// Either everything is saved or nothing. A dry run only tells what would change.
func (s *service) ImportSettings(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.SettingsImportRequest) (*collectorfleettypes.SettingsImportResult, error) {
	file, err := collectorfleettypes.ParseSettingsFile(req.YAML)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	cipher := s.cipher
	s.mu.RUnlock()
	now := s.now()
	run := &settingsImport{
		store:      s.store,
		cipher:     cipher,
		orgID:      orgID,
		user:       user,
		audit:      types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		req:        req,
		file:       file,
		deployed:   s.deployedSecretFiles,
		clusterIDs: map[string]valuer.UUID{},
		fileNames:  map[string]string{},
		result: &collectorfleettypes.SettingsImportResult{
			Saved:           !req.DryRun,
			Changes:         []collectorfleettypes.SettingsChange{},
			MissingClusters: []collectorfleettypes.MissingCluster{},
			MissingSecrets:  []string{},
		},
	}
	if err := s.store.RunInTx(ctx, func(ctx context.Context) error {
		revision, err := s.settingsRevision(ctx, orgID, req)
		if err != nil {
			return err
		}
		if !req.DryRun && req.Revision != "" && req.Revision != revision {
			return errors.Newf(errors.TypeAlreadyExists, errors.CodeAlreadyExists, "the settings changed after the preview, so look at the changes again")
		}
		run.result.Revision = revision
		for _, step := range []func(context.Context) error{run.mapExistingSecretFiles, run.clusters, run.secrets, run.sources, run.pipelines} {
			if err := step(ctx); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return run.result, nil
}

// settingsRevision changes with everything that decides what an import does.
func (s *service) settingsRevision(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.SettingsImportRequest) (string, error) {
	current, err := s.currentSettings(ctx, orgID, "")
	if err != nil {
		return "", err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return "", err
	}
	files := make(map[string]string, len(secrets))
	for _, secret := range secrets {
		files[secret.Name] = secret.FileName
	}
	encoded, err := json.Marshal([]any{current, files, req.YAML, req.Clusters})
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the settings")
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

type settingsImport struct {
	store  Store
	cipher *SecretCipher
	orgID  valuer.UUID
	user   string
	audit  types.TimeAuditable
	req    *collectorfleettypes.SettingsImportRequest
	file   *collectorfleettypes.SettingsFile
	result *collectorfleettypes.SettingsImportResult
	// clusterIDs has no entry for a cluster that the user must still choose.
	clusterIDs map[string]valuer.UUID
	// fileNames maps the secret files of the imported file to those of the same secrets here.
	fileNames map[string]string
	// deployed returns the secret files that the collectors of a cluster can read now.
	deployed func(context.Context, valuer.UUID) (map[string]struct{}, error)
}

// record adds a change, and tells whether there is something to write.
func (i *settingsImport) record(change collectorfleettypes.SettingsChange, exists bool) bool {
	switch {
	case !exists:
		change.Action = collectorfleettypes.SettingsActionAdd
	case len(change.Fields) > 0:
		change.Action = collectorfleettypes.SettingsActionChange
	default:
		change.Action = collectorfleettypes.SettingsActionSame
	}
	i.result.Changes = append(i.result.Changes, change)
	return change.Action != collectorfleettypes.SettingsActionSame && !i.req.DryRun
}

// mapExistingSecretFiles pre-populates exported->local secret filenames before clusters() remaps TLS paths.
func (i *settingsImport) mapExistingSecretFiles(ctx context.Context) error {
	if len(i.file.Secrets) == 0 {
		return nil
	}
	saved, err := i.store.ListSecrets(ctx, i.orgID)
	if err != nil {
		return err
	}
	localByName := make(map[string]string, len(saved))
	for _, sec := range saved {
		localByName[sec.Name] = sec.FileName
	}
	for _, want := range i.file.Secrets {
		name := strings.TrimSpace(want.Name)
		fileName := strings.TrimSpace(want.FileName)
		if fileName == "" {
			fileName = name
		}
		if local, ok := localByName[name]; ok && fileName != "" {
			i.fileNames[fileName] = local
		}
	}
	return nil
}

func (i *settingsImport) remapDeliveryPaths(cfg *collectorfleettypes.DestinationConfig, extras []collectorfleettypes.ExtraDestination) {
	if cfg != nil {
		cfg.CAFile = i.localPath(cfg.CAFile)
		cfg.CertFile = i.localPath(cfg.CertFile)
		cfg.KeyFile = i.localPath(cfg.KeyFile)
	}
	for idx := range extras {
		extras[idx].CAFile = i.localPath(extras[idx].CAFile)
		extras[idx].CertFile = i.localPath(extras[idx].CertFile)
		extras[idx].KeyFile = i.localPath(extras[idx].KeyFile)
	}
}

func normalizeClusterDelivery(cfg *collectorfleettypes.DestinationConfig, extras []collectorfleettypes.ExtraDestination, rules []collectorfleettypes.RoutingRule) (collectorfleettypes.DestinationConfig, []collectorfleettypes.ExtraDestination, []collectorfleettypes.RoutingRule) {
	var c collectorfleettypes.DestinationConfig
	if cfg != nil {
		c = *cfg
	}
	normCfg, err := collectorfleettypes.ValidateDestinationConfig(c)
	if err == nil {
		c = normCfg
	}
	cleanExtras := make([]collectorfleettypes.ExtraDestination, 0, len(extras))
	cleanExtras = append(cleanExtras, extras...)
	cleanRules := make([]collectorfleettypes.RoutingRule, 0, len(rules))
	cleanRules = append(cleanRules, rules...)
	return c, cleanExtras, cleanRules
}

func isDefaultDeliveryConfig(cfg collectorfleettypes.DestinationConfig) bool {
	norm, err := collectorfleettypes.ValidateDestinationConfig(cfg)
	if err == nil {
		cfg = norm
	}
	defaultCfg := collectorfleettypes.DestinationConfig{
		Protocol:    collectorfleettypes.DestinationProtocolHTTP,
		Compression: collectorfleettypes.CompressionGzip,
	}
	return reflect.DeepEqual(cfg, defaultCfg)
}

func stripDeliveryHeadersForCompare(cfg collectorfleettypes.DestinationConfig, extras []collectorfleettypes.ExtraDestination) (collectorfleettypes.DestinationConfig, []collectorfleettypes.ExtraDestination) {
	cfg.Headers = nil
	outExtras := make([]collectorfleettypes.ExtraDestination, len(extras))
	for idx, extra := range extras {
		extra.Headers = nil
		outExtras[idx] = extra
	}
	return cfg, outExtras
}

func (i *settingsImport) clusters(ctx context.Context) error {
	saved, err := i.store.ListClusters(ctx, i.orgID)
	if err != nil {
		return err
	}
	existing := make(map[string]collectorfleettypes.CollectorCluster, len(saved))
	for _, cluster := range saved {
		existing[cluster.Name] = cluster
	}
	inFile := make(map[string]struct{}, len(i.file.Clusters))
	type resolvedDelivery struct {
		present bool
		cfg     collectorfleettypes.DestinationConfig
		extras  []collectorfleettypes.ExtraDestination
		rules   []collectorfleettypes.RoutingRule
	}
	deliveries := make([]resolvedDelivery, len(i.file.Clusters))
	for index := range i.file.Clusters {
		cluster := &i.file.Clusters[index]
		name, endpoint, err := collectorfleettypes.ValidateClusterInput(cluster.Name, cluster.DataEndpoint)
		if err != nil {
			return inItem(err, "cluster", cluster.Name)
		}
		labels, err := collectorfleettypes.ValidateClusterLabels(cluster.Labels)
		if err != nil {
			return inItem(err, "cluster", name)
		}
		cluster.Name, cluster.DataEndpoint, cluster.Labels = name, endpoint, labels
		if _, ok := inFile[cluster.Name]; ok {
			return duplicate("cluster", cluster.Name)
		}
		inFile[cluster.Name] = struct{}{}

		// Presence of any delivery pointer explicitly manages those fields (including {} / [] to clear);
		// omitting all three keeps compatibility with older settings files that do not declare delivery.
		if cluster.DestinationConfig != nil || cluster.ExtraDestinations != nil || cluster.RoutingRules != nil {
			cur, hasExisting := existing[name]
			var cfg collectorfleettypes.DestinationConfig
			switch {
			case cluster.DestinationConfig != nil:
				cfg = *cluster.DestinationConfig
			case hasExisting && cur.DestinationConfig != nil:
				cfg = *cur.DestinationConfig
			}
			var extras []collectorfleettypes.ExtraDestination
			switch {
			case cluster.ExtraDestinations != nil:
				extras = slices.Clone(*cluster.ExtraDestinations)
			case hasExisting:
				extras = slices.Clone(cur.ExtraDestinations)
			}
			var rules []collectorfleettypes.RoutingRule
			switch {
			case cluster.RoutingRules != nil:
				rules = slices.Clone(*cluster.RoutingRules)
			case hasExisting:
				rules = slices.Clone(cur.RoutingRules)
			}
			i.remapDeliveryPaths(&cfg, extras)
			validated, err := collectorfleettypes.ValidateClusterDeliveryPayload(collectorfleettypes.ClusterDeliveryPayload{
				DestinationConfig: cfg,
				ExtraDestinations: extras,
				RoutingRules:      rules,
			})
			if err != nil {
				return inItem(err, "cluster", name)
			}
			cluster.DestinationConfig = &validated.DestinationConfig
			cluster.ExtraDestinations = &validated.ExtraDestinations
			cluster.RoutingRules = &validated.RoutingRules
			deliveries[index] = resolvedDelivery{
				present: true,
				cfg:     validated.DestinationConfig,
				extras:  validated.ExtraDestinations,
				rules:   validated.RoutingRules,
			}
		}
	}

	var unresolved []string
	replaced := map[string]struct{}{}
	for _, name := range i.file.ClusterNames() {
		if cluster, ok := existing[name]; ok {
			i.clusterIDs[name] = cluster.ID
			continue
		}
		_, canCreate := inFile[name]
		i.result.MissingClusters = append(i.result.MissingClusters, collectorfleettypes.MissingCluster{Name: name, CanCreate: canCreate})
		if other := i.req.Clusters[name]; other != "" {
			cluster, ok := existing[other]
			if !ok {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster %q, chosen instead of %q, does not exist", other, name)
			}
			i.clusterIDs[name] = cluster.ID
			replaced[name] = struct{}{}
			continue
		}
		if !canCreate {
			unresolved = append(unresolved, name)
		}
	}
	if len(unresolved) > 0 && !i.req.DryRun {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose which clusters to use instead of: %s", strings.Join(unresolved, ", "))
	}

	for index, want := range i.file.Clusters {
		if _, ok := replaced[want.Name]; ok {
			continue
		}
		cluster, exists := existing[want.Name]
		change := collectorfleettypes.SettingsChange{Kind: collectorfleettypes.SettingsKindCluster, Name: want.Name}
		deliv := deliveries[index]
		if exists {
			deliveryChanged := false
			if deliv.present {
				curCfg, curExtras, curRules := normalizeClusterDelivery(cluster.DestinationConfig, cluster.ExtraDestinations, cluster.RoutingRules)
				wCfg, wExtras, wRules := normalizeClusterDelivery(&deliv.cfg, deliv.extras, deliv.rules)
				resetToDefault := isDefaultDeliveryConfig(wCfg) && len(wExtras) == 0 && len(wRules) == 0
				if resetToDefault {
					// Clearing delivery to empty defaults must also detect and clear existing static headers.
					deliveryChanged = !reflect.DeepEqual(curCfg, wCfg) ||
						!reflect.DeepEqual(curExtras, wExtras) ||
						!reflect.DeepEqual(curRules, wRules)
				} else {
					curCmpCfg, curCmpExtras := stripDeliveryHeadersForCompare(curCfg, curExtras)
					wCmpCfg, wCmpExtras := stripDeliveryHeadersForCompare(wCfg, wExtras)
					deliveryChanged = !reflect.DeepEqual(curCmpCfg, wCmpCfg) ||
						!reflect.DeepEqual(curCmpExtras, wCmpExtras) ||
						!reflect.DeepEqual(curRules, wRules)
				}
			}
			change.Fields = changedFields(
				field{"data endpoint", cluster.DataEndpoint != want.DataEndpoint},
				field{"labels", !maps.Equal(cluster.Labels, want.Labels)},
				field{"delivery", deliveryChanged},
			)
		} else {
			// Nobody knows the token. The user replaces it to get the install command.
			token, err := collectorfleettypes.GenerateClusterToken()
			if err != nil {
				return err
			}
			cluster = collectorfleettypes.CollectorCluster{
				Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
				TimeAuditable: i.audit,
				OrgID:         i.orgID,
				Name:          want.Name,
				TokenHash:     collectorfleettypes.HashClusterToken(token),
			}
			i.clusterIDs[want.Name] = cluster.ID
		}
		if !i.record(change, exists) {
			continue
		}
		cluster.DataEndpoint, cluster.Labels, cluster.UpdatedAt = want.DataEndpoint, want.Labels, i.audit.UpdatedAt
		if deliv.present {
			cfgCopy := deliv.cfg
			cluster.DestinationConfig = &cfgCopy
			cluster.ExtraDestinations = deliv.extras
			cluster.RoutingRules = deliv.rules
		}
		save := i.store.CreateCluster
		if exists {
			save = i.store.UpdateCluster
		}
		if err := save(ctx, &cluster); err != nil {
			return err
		}
		if exists && deliv.present {
			if err := i.store.UpdateClusterDelivery(ctx, i.orgID, cluster.ID, cluster.DestinationConfig, cluster.ExtraDestinations, cluster.RoutingRules, i.audit.UpdatedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

// secrets leaves those that exist as they are.
func (i *settingsImport) secrets(ctx context.Context) error {
	saved, err := i.store.ListSecrets(ctx, i.orgID)
	if err != nil {
		return err
	}
	names := map[string]string{}
	files := map[string]string{}
	for _, secret := range saved {
		names[secret.Name] = secret.FileName
		files[secret.FileName] = secret.Name
	}
	var deployed map[string]struct{}
	seen := map[string]struct{}{}
	seenFiles := map[string]string{}
	for _, want := range i.file.Secrets {
		want.Kind = strings.ToLower(strings.TrimSpace(want.Kind))
		given := i.req.SecretValues[strings.TrimSpace(want.Name)]
		value := ""
		if want.Kind == collectorfleettypes.SecretKindUI {
			// Only its presence is checked here.
			value = cmp.Or(given, "missing")
		}
		name, kind, fileName, err := collectorfleettypes.ValidateSecretInput(collectorfleettypes.PostableSecret{
			Name: want.Name, Kind: want.Kind, FileName: want.FileName, Value: value,
		})
		if err != nil {
			return inItem(err, "secret", want.Name)
		}
		if _, ok := seen[name]; ok {
			return duplicate("secret", name)
		}
		seen[name] = struct{}{}
		// Sources name certificates by file, so the same one twice would be ambiguous.
		if other, ok := seenFiles[fileName]; ok {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "secrets %q and %q have the same file name", other, name)
		}
		seenFiles[fileName] = name
		current, exists := names[name]
		if exists {
			i.fileNames[fileName] = current
		}
		if owner, ok := files[fileName]; ok && !exists {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q cannot be added: secret %q has the same file name", name, owner)
		}
		if !exists {
			names[name] = fileName
			files[fileName] = name
		}
		if !exists && kind == collectorfleettypes.SecretKindUI {
			if err := i.cipher.Ready(); err != nil {
				return err
			}
			if deployed == nil {
				if deployed, err = i.deployedFiles(ctx); err != nil {
					return err
				}
			}
			if _, ok := deployed[fileName]; ok {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q cannot be added: collectors already read a file named %q, and would get the value before you apply", name, fileName)
			}
			i.result.MissingSecrets = append(i.result.MissingSecrets, name)
		}
		if !i.record(collectorfleettypes.SettingsChange{Kind: collectorfleettypes.SettingsKindSecret, Name: name}, exists) {
			continue
		}
		ciphertext := ""
		if kind == collectorfleettypes.SecretKindUI {
			if given == "" {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "enter the value of secret %q", name)
			}
			if ciphertext, err = i.cipher.Encrypt(given); err != nil {
				return err
			}
		}
		if err := i.store.CreateSecret(ctx, &collectorfleettypes.CollectorSecret{
			Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
			TimeAuditable: i.audit,
			OrgID:         i.orgID,
			Name:          name,
			Kind:          kind,
			FileName:      fileName,
			Ciphertext:    ciphertext,
		}); err != nil {
			return err
		}
	}
	for _, source := range i.file.Sources {
		if name := strings.TrimSpace(source.Spec.SecretName); name != "" {
			if _, ok := names[name]; !ok {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "source %q uses secret %q, which is neither here nor in the file", source.Name, name)
			}
		}
	}
	for _, cluster := range i.file.Clusters {
		var extras []collectorfleettypes.ExtraDestination
		if cluster.ExtraDestinations != nil {
			extras = *cluster.ExtraDestinations
		}
		for _, secName := range collectorfleettypes.DeliverySecretNames(cluster.DestinationConfig, extras) {
			if _, ok := names[secName]; !ok {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster %q uses secret %q, which is neither here nor in the file", cluster.Name, secName)
			}
		}
	}
	return nil
}

func (i *settingsImport) deployedFiles(ctx context.Context) (map[string]struct{}, error) {
	clusters, err := i.store.ListClusters(ctx, i.orgID)
	if err != nil {
		return nil, err
	}
	all := map[string]struct{}{}
	for _, cluster := range clusters {
		files, err := i.deployed(ctx, cluster.ID)
		if err != nil {
			return nil, err
		}
		maps.Copy(all, files)
	}
	return all, nil
}

// localPath follows a secret that has another file name here.
func (i *settingsImport) localPath(path string) string {
	if name, ok := i.fileNames[strings.TrimPrefix(path, collectorfleettypes.SecretBaseDir)]; ok && path != "" {
		return collectorfleettypes.FormatSecretFilePath(name)
	}
	return path
}

func (i *settingsImport) sources(ctx context.Context) error {
	saved, links, err := i.store.ListSources(ctx, i.orgID)
	if err != nil {
		return err
	}
	existing := make(map[string]collectorfleettypes.CollectorSource, len(saved))
	for _, source := range saved {
		existing[source.Name] = source
	}
	seen := map[string]struct{}{}
	for _, want := range i.file.Sources {
		name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(want.Kind, want.Name, want.Spec)
		if err != nil {
			return inItem(err, "source", want.Name)
		}
		if _, ok := seen[name]; ok {
			return duplicate("source", name)
		}
		seen[name] = struct{}{}
		spec.CAFile, spec.CertFile, spec.KeyFile = i.localPath(spec.CAFile), i.localPath(spec.CertFile), i.localPath(spec.KeyFile)
		enabled := want.Enabled == nil || *want.Enabled
		encoded, err := json.Marshal(spec)
		if err != nil {
			return errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
		}
		clusterIDs := i.clusterIDsOf(want.Clusters)
		idStrings := make([]string, len(clusterIDs))
		for idx, cid := range clusterIDs {
			idStrings[idx] = cid.StringValue()
		}
		var mappedOverrides map[string]collectorfleettypes.SourceClusterOverride
		for cname, ov := range want.ClusterOverrides {
			if cid, ok := i.clusterIDs[cname]; ok && !ov.IsEmpty() {
				if mappedOverrides == nil {
					mappedOverrides = map[string]collectorfleettypes.SourceClusterOverride{}
				}
				mappedOverrides[cid.StringValue()] = ov
			}
		}
		if len(mappedOverrides) > 0 {
			mappedOverrides, err = collectorfleettypes.ValidateSourceClusterOverrides(want.Kind, name, spec, mappedOverrides, idStrings)
			if err != nil {
				return inItem(err, "source", want.Name)
			}
		}
		source, exists := existing[name]
		change := collectorfleettypes.SettingsChange{Kind: collectorfleettypes.SettingsKindSource, Name: name}
		if exists {
			if source.Kind != collectorfleettypes.SourceKindOf(want.Kind) {
				return errors.NewInvalidInputf(errors.CodeInvalidInput, "source %q exists already with the kind %s, so delete it or use another name", name, source.Kind)
			}
			current, err := decodeSourceSpec(source)
			if err != nil {
				return err
			}
			currentSpec, err := json.Marshal(current)
			if err != nil {
				return errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
			}
			change.Fields = changedFields(
				field{"settings", string(currentSpec) != string(encoded)},
				field{"on or off", source.Enabled != enabled},
				field{"clusters", !sameIDs(links[source.ID.StringValue()], clusterIDs)},
				field{"overrides", !reflect.DeepEqual(source.ClusterOverrides, mappedOverrides)},
			)
		} else {
			source = collectorfleettypes.CollectorSource{
				Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
				TimeAuditable: i.audit,
				OrgID:         i.orgID,
				Kind:          collectorfleettypes.SourceKindOf(want.Kind),
				Name:          name,
			}
		}
		if !i.record(change, exists) {
			continue
		}
		source.Spec, source.Enabled, source.ClusterOverrides, source.UpdatedAt = string(encoded), enabled, mappedOverrides, i.audit.UpdatedAt
		save := i.store.CreateSource
		if exists {
			save = i.store.UpdateSource
		}
		if err := save(ctx, &source, clusterIDs); err != nil {
			return err
		}
	}
	return nil
}

func (i *settingsImport) pipelines(ctx context.Context) error {
	saved, err := i.store.ListPipelines(ctx, i.orgID, "")
	if err != nil {
		return err
	}
	type key struct{ signal, name string }
	existing := make(map[key]collectorfleettypes.CollectorPipeline, len(saved))
	current := map[string][]valuer.UUID{}
	for _, pipeline := range saved {
		existing[key{pipeline.Signal, pipeline.Name}] = pipeline
		current[pipeline.Signal] = append(current[pipeline.Signal], pipeline.ID)
	}
	imported := map[string][]valuer.UUID{}
	seen := map[key]struct{}{}
	for _, want := range i.file.Pipelines {
		if err := collectorfleettypes.ValidatePipelineSignal(want.Signal); err != nil {
			return inItem(err, "pipeline", want.Name)
		}
		enabled := want.Enabled == nil || *want.Enabled
		if enabled && !want.AllClusters && len(want.Clusters) == 0 && len(want.LabelSelector) == 0 {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "%s pipeline %q is on, so it must have clusters or a label selector", want.Signal, want.Name)
		}
		clusterIDs := i.clusterIDsOf(want.Clusters)
		update := collectorfleettypes.UpdatablePipeline{
			Name:          want.Name,
			Description:   want.Description,
			Enabled:       enabled,
			PipelineSpec:  want.PipelineSpec,
			AllClusters:   want.AllClusters,
			LabelSelector: want.LabelSelector,
		}
		for _, id := range clusterIDs {
			update.ClusterIDs = append(update.ClusterIDs, id.StringValue())
		}
		next := collectorfleettypes.CollectorPipeline{
			Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
			TimeAuditable: i.audit,
			UserAuditable: types.UserAuditable{CreatedBy: i.user, UpdatedBy: i.user},
			OrgID:         i.orgID,
			Signal:        want.Signal,
		}
		if err := next.Set(update); err != nil {
			return inItem(err, want.Signal+" pipeline", want.Name)
		}
		id := key{next.Signal, next.Name}
		if _, ok := seen[id]; ok {
			return duplicate(want.Signal+" pipeline", next.Name)
		}
		seen[id] = struct{}{}

		old, exists := existing[id]
		change := collectorfleettypes.SettingsChange{Kind: collectorfleettypes.SettingsKindPipeline, Signal: next.Signal, Name: next.Name}
		if exists {
			next.ID, next.Position, next.CreatedAt, next.CreatedBy = old.ID, old.Position, old.CreatedAt, old.CreatedBy
			change.Fields = changedFields(
				field{"rules", old.Rules != next.Rules},
				field{"description", old.Description != next.Description},
				field{"on or off", old.Enabled != next.Enabled},
				field{"clusters", old.AllClusters != next.AllClusters || !maps.Equal(old.LabelSelector, next.LabelSelector) || (!next.AllClusters && len(next.LabelSelector) == 0 && !sameIDs(old.ClusterIDs, clusterIDs))},
			)
		}
		imported[next.Signal] = append(imported[next.Signal], next.ID)
		if !i.record(change, exists) {
			continue
		}
		save := i.store.CreatePipeline
		if exists {
			save = i.store.UpdatePipeline
		}
		if err := save(ctx, &next); err != nil {
			return err
		}
	}
	for _, signal := range []string{collectorfleettypes.PipelineSignalMetrics, collectorfleettypes.PipelineSignalTraces, collectorfleettypes.PipelineSignalLogs} {
		order := mergeOrder(current[signal], imported[signal])
		if slices.Equal(order[:len(current[signal])], current[signal]) {
			continue
		}
		change := collectorfleettypes.SettingsChange{Kind: collectorfleettypes.SettingsKindOrder, Signal: signal, Fields: []string{"order"}}
		if !i.record(change, true) {
			continue
		}
		if err := i.store.ReorderPipelines(ctx, i.orgID, signal, order); err != nil {
			return err
		}
	}
	return nil
}

// mergeOrder puts the imported ones in the order of the file. Those that are not in the
// file keep their place, and new ones without a place go to the end.
func mergeOrder(current, imported []valuer.UUID) []valuer.UUID {
	order := make([]valuer.UUID, 0, len(current)+len(imported))
	next := 0
	for _, id := range current {
		if slices.Contains(imported, id) {
			id = imported[next]
			next++
		}
		order = append(order, id)
	}
	return append(order, imported[next:]...)
}

// clusterIDsOf leaves out the clusters that the user must still choose.
func (i *settingsImport) clusterIDsOf(names []string) []valuer.UUID {
	ids := make([]valuer.UUID, 0, len(names))
	for _, name := range names {
		if id, ok := i.clusterIDs[name]; ok && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func sameIDs(current []string, wanted []valuer.UUID) bool {
	if len(current) != len(wanted) {
		return false
	}
	return !slices.ContainsFunc(wanted, func(id valuer.UUID) bool {
		return !slices.Contains(current, id.StringValue())
	})
}

type field struct {
	name    string
	changed bool
}

func changedFields(fields ...field) []string {
	var names []string
	for _, field := range fields {
		if field.changed {
			names = append(names, field.name)
		}
	}
	return names
}

func inItem(err error, kind, name string) error {
	if !errors.Ast(err, errors.TypeInvalidInput) {
		return err
	}
	return errors.NewInvalidInputf(errors.CodeInvalidInput, "%s %q: %s", kind, name, err.Error())
}

func duplicate(kind, name string) error {
	return errors.NewInvalidInputf(errors.CodeInvalidInput, "%s %q is in the file twice", kind, name)
}

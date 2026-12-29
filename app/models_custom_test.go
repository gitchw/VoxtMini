package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hehehai/VoxtMini/internal/hotkey"
	"github.com/hehehai/VoxtMini/internal/local"
	"github.com/hehehai/VoxtMini/internal/models"
	"github.com/hehehai/VoxtMini/internal/omni"
	"github.com/hehehai/VoxtMini/internal/omni/omnitest"
	"github.com/hehehai/VoxtMini/internal/settings"
)

func TestCustomASRFolder(t *testing.T) {
	log := fakeOmni(t, omnitest.Opts{})
	a, _, tt := newTestApp(t)
	tt.Resize(windowWidth, 3200)
	a.navigate(modelsPath + "/local")
	click(t, tt, "Advanced")
	dir := t.TempDir()
	old := chooseFolder
	chooseFolder = func(_ *app, _, _ string, then func(string)) { then(dir) }
	t.Cleanup(func() { chooseFolder = old })
	click(t, tt, "Choose folder")
	if a.settings.Get().Models.CustomASRDir != "" {
		t.Fatal("saved an empty folder")
	}
	for name, data := range map[string]string{
		"config.json":           `{"model_type":"qwen3_asr","quantization":{"bits":4,"group_size":64},"thinker_config":{"audio_config":{"n_window":50},"text_config":{"hidden_size":1024}}}`,
		"tokenizer_config.json": `{"added_tokens_decoder":{"1":{}}}`,
		"model.safetensors":     "fixture", "merges.txt": "fixture", "vocab.json": "{}",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	click(t, tt, "Choose folder")
	if a.settings.Get().Models.CustomASRDir != dir || models.ASRCustom != omni.ASRCustom {
		t.Fatal("folder was not linked to the custom model")
	}
	if _, ok := a.featureModel(local.ASR, hotkey.Transcribe); ok {
		t.Fatal("Automatic picked the custom folder")
	}
	if _, _, err := a.local.ASR(t.Context(), ""); !errors.Is(err, local.ErrNotInstalled) {
		t.Fatalf("Automatic: %v", err)
	}
	a.updateSettings(func(s *settings.Settings) { s.Features.Transcribe.ASR = models.ASRCustom })
	if m, ok := a.featureModel(local.ASR, hotkey.Transcribe); !ok || m.Name != "Custom Qwen3-ASR" {
		t.Fatalf("selection: %+v", m)
	}
	if _, m, err := a.local.ASR(t.Context(), models.ASRCustom); err != nil || m.ID != models.ASRCustom {
		t.Fatalf("open: %+v, %v", m, err)
	}
	eventually(t, "custom server", func() bool {
		return len(omnitest.Of(omnitest.Records(log), "launch")) != 0
	})
	launch := omnitest.Of(omnitest.Records(log), "launch")[0]
	if launch.Binary != omni.ServerQwen3ASR || !slices.Contains(launch.Args, dir) {
		t.Fatalf("launch: %+v", launch)
	}
	if err := os.Remove(filepath.Join(dir, "merges.txt")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.local.ASR(t.Context(), models.ASRCustom); err == nil {
		t.Fatal("reopened an incomplete folder")
	}
	click(t, tt, "Forget folder")
	if s := a.settings.Get(); s.Models.CustomASRDir != "" || s.Features.Transcribe.ASR != "" || len(a.installed(local.ASR)) != 0 {
		t.Fatal("folder or selection retained")
	}
	if _, err := os.Stat(filepath.Join(dir, "model.safetensors")); err != nil {
		t.Fatal("forgetting the folder removed its files")
	}
}

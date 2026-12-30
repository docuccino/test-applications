package storerooms

import (
	"encoding/base64"
	"encoding/json"
	"net/netip"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	storerooms, err := model.Query[models.Storeroom]().OrderBy("floor").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byFloor := map[int8][]models.Storeroom{}
	for _, storeroom := range storerooms {
		byFloor[storeroom.Floor] = append(byFloor[storeroom.Floor], storeroom)
	}

	return web.JSON(byFloor)
}

func Show(r *web.Request) *web.Response {
	storeroom, err := model.FromRoute[models.Storeroom](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storeroom)
}

type sensorForm struct {
	Address     string  `json:"address"`
	Gateway     string  `json:"gateway"`
	Fallback    *string `json:"fallback"`
	MAC         string  `json:"mac"`
	Calibration string  `json:"calibration"`
	Firmware    *string `json:"firmware"`
	Extra       string  `json:"extra"`
}

func (f *sensorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Address, rule.Required, rule.IP),
		rule.Field(&f.Gateway, rule.Required, rule.IPv4, rule.Different(&f.Address)),
		rule.Field(&f.Fallback, rule.IPv6),
		rule.Field(&f.MAC, rule.Required, rule.MACAddress).Label("MAC address"),
		rule.Field(&f.Calibration, rule.Required, rule.Base64),
		rule.Field(&f.Firmware, rule.UUIDVersion(7)),
		rule.Field(&f.Extra, rule.JSON),
	)
}

// ReplaceSensor records the sensor that measures a storeroom.
func ReplaceSensor(r *web.Request) *web.Response {
	storeroom, err := model.FromRoute[models.Storeroom](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[sensorForm]()
	if err != nil {
		return web.Fail(err)
	}

	address, err := netip.ParseAddr(form.Address)
	if err != nil {
		return web.Fail(err)
	}
	storeroom.SensorAddress = &address
	if storeroom.Calibration, err = base64.StdEncoding.DecodeString(form.Calibration); err != nil {
		return web.Fail(err)
	}
	if form.Extra != "" {
		var extra any
		if err := json.Unmarshal([]byte(form.Extra), &extra); err != nil {
			return web.Fail(err)
		}
		if storeroom.Settings.V == nil {
			storeroom.Settings.V = map[string]any{}
		}
		storeroom.Settings.V["sensor"] = extra
	}
	if err := model.Save(r, &storeroom); err != nil {
		return web.Fail(err)
	}

	return web.JSON(storeroom)
}

type settingsForm struct {
	Settings map[string]any `json:"settings"`
	Lux      any            `json:"lux"`
	Staffed  any            `json:"staffed_only"`
	Label    any            `json:"label"`
	Fan      any            `json:"fan_speed"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Settings, rule.AllowedKeys("shutters", "alarm"), rule.RequiredKeys("alarm")),
		rule.Field(&f.Lux, rule.Required, rule.Integer, rule.Between(10, 300)),
		rule.Field(&f.Staffed, rule.Boolean),
		rule.Field(&f.Label, rule.String, rule.Max(20)),
		rule.Field(&f.Fan, rule.Numeric, rule.Min(0)),
	)
}

// Configure merges whatever settings the panel sent into those of the storeroom.
func Configure(r *web.Request) *web.Response {
	storeroom, err := model.FromRoute[models.Storeroom](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	settings := map[string]any{}
	for key, value := range form.Settings {
		settings[key] = value
	}
	for key, value := range map[string]any{
		"lux": form.Lux, "staffed_only": form.Staffed, "label": form.Label, "fan_speed": form.Fan,
	} {
		if value != nil {
			settings[key] = value
		}
	}
	if err := model.Update(r, &storeroom, db.Values{"settings": db.NewJSON(settings)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}

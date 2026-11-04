//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for configuration errors.
const (
	// DescKeyErrConfigGoldenNotFound is the text key for err config golden not
	// found messages.
	DescKeyErrConfigGoldenNotFound = "err.config.golden-not-found"
	// DescKeyErrConfigInvalidTool is the text key for err config invalid tool
	// messages.
	DescKeyErrConfigInvalidTool = "err.config.invalid-tool"
	// DescKeyErrConfigMarshalPlugins is the text key for err config marshal
	// plugins messages.
	DescKeyErrConfigMarshalPlugins = "err.config.marshal-plugins"
	// DescKeyErrConfigMarshalSettings is the text key for err config marshal
	// settings messages.
	DescKeyErrConfigMarshalSettings = "err.config.marshal-settings"
	// DescKeyErrConfigReadEmbeddedSchema is the text key for err config read
	// embedded schema messages.
	DescKeyErrConfigReadEmbeddedSchema = "err.config.read-embedded-schema"
	// DescKeyErrConfigReadProfile is the text key for err config read profile
	// messages.
	DescKeyErrConfigReadProfile = "err.config.read-profile"
	// DescKeyErrConfigSettingsNotFound is the text key for err config settings
	// not found messages.
	DescKeyErrConfigSettingsNotFound = "err.config.settings-not-found"
	// DescKeyErrConfigUnknownProfile is the text key for err config unknown
	// profile messages.
	DescKeyErrConfigUnknownProfile = "err.config.unknown-profile"
	// DescKeyErrConfigUnknownUpdateType is the text key for err config unknown
	// update type messages.
	DescKeyErrConfigUnknownUpdateType = "err.config.unknown-update-type"
	// DescKeyErrConfigUnsupportedTool is the text key for err config unsupported
	// tool messages.
	DescKeyErrConfigUnsupportedTool = "err.config.unsupported-tool"
	// DescKeyErrConfigInvalidRegime is the text key for invalid loop regime
	// errors.
	DescKeyErrConfigInvalidRegime = "err.config.invalid-regime"
	// DescKeyErrConfigNegativeMaxTurns is the text key for negative --max-turns
	// errors.
	DescKeyErrConfigNegativeMaxTurns = "err.config.negative-max-turns"
	// DescKeyErrConfigMaxTurnsUnsupported is the text key for --max-turns
	// used with a loop tool that has no turn cap.
	DescKeyErrConfigMaxTurnsUnsupported = "err.config.max-turns-unsupported"
)

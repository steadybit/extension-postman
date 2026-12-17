// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package extpostman

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extcmd"
	"github.com/steadybit/extension-kit/extconversion"
	"github.com/steadybit/extension-kit/extfile"
	"github.com/steadybit/extension-kit/extmask"
	"github.com/steadybit/extension-kit/extutil"
)

type PostmanAction struct {
}

type PostmanState struct {
	Command         []string `json:"command"`
	Pid             int      `json:"pid"`
	CmdStateID      string   `json:"cmdStateId"`
	WorkDir         string   `json:"workDir"`
	StdOutLineCount int      `json:"stdOutLineCount"`
}

type PostmanConfig struct {
	EnvironmentIdOrName string
	Environment         []map[string]string
	Verbose             bool
	Bail                bool
	Timeout             int
	TimeoutRequest      int
	Iterations          int
}

func NewPostmanAction() action_kit_sdk.Action[PostmanState] {
	return PostmanAction{}
}

// Make sure PostmanAction implements all required interfaces
var _ action_kit_sdk.Action[PostmanState] = (*PostmanAction)(nil)
var _ action_kit_sdk.ActionWithStatus[PostmanState] = (*PostmanAction)(nil)
var _ action_kit_sdk.ActionWithStop[PostmanState] = (*PostmanAction)(nil)

func (f PostmanAction) NewEmptyState() PostmanState {
	return PostmanState{}
}

func (f PostmanAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          targetID + ".run",
		Label:       "Postman",
		Description: "Integrate a Postman collection via the Postman API.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Kind:        action_kit_api.Check,
		Icon:        new(icon),
		Technology:  new("Postman"),

		TargetSelection: new(action_kit_api.TargetSelection{
			// The target type this action is for
			TargetType: targetID,
			// You can provide a list of target templates to help the user select targets.
			// A template can be used to pre-fill a selection
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label: "Collection name",
					Query: "postman.collection.name=\"\"",
				},
				{
					Label: "Collection ID",
					Query: "postman.collection.id=\"\"",
				},
			}),
		}),
		TimeControl:     action_kit_api.TimeControlInternal,
		ParameterGroups: new([]action_kit_api.ParameterGroup{environmentGroup, runSettingsGroup}),
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Estimated duration",
				DefaultValue: new("30s"),
				Description:  new("As long as you have no timeout in place, the step will run as long as needed. You can set this estimation to size the step in the experiment editor for a better understanding of the time schedule."),
				Required:     new(true),
				Type:         action_kit_api.ActionParameterTypeDuration,
			},
			{
				Name:         "iterations",
				Label:        "Iterations",
				Description:  new("Number of iterations to run the collection."),
				Required:     new(false),
				Type:         action_kit_api.ActionParameterTypeInteger,
				DefaultValue: new("1"),
			},
			{
				Name:        "environmentIdOrName",
				Label:       "Environment ID or name",
				Description: new("UID or unique name of the Postman environment."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeString,
				Group:       new(groupEnvironment),
			},
			{
				Name:        "environment",
				Label:       "Environment variables",
				Description: new("Environment variables which will be passed to your Postman collection."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeKeyValue,
				Advanced:    new(true),
				Group:       new(groupEnvironment),
			},
			{
				Name:        "timeout",
				Label:       "Timeout",
				Description: new("The time to wait for the entire collection run to complete execution. Hint: If you hit this timeout, no reports will be generated."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeDuration,
				Advanced:    new(true),
				Group:       new(groupRunSettings),
			},
			{
				Name:        "timeoutRequest",
				Label:       "Request timeout",
				Description: new("The request timeout for each request."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeDuration,
				Advanced:    new(true),
				Group:       new(groupRunSettings),
			},
			{
				Name:        "verbose",
				Label:       "Verbose",
				Description: new("Show detailed information of collection run and each request sent."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeBoolean,
				Advanced:    new(true),
				Group:       new(groupRunSettings),
			},
			{
				Name:        "bail",
				Label:       "Bail",
				Description: new("Stops the runner when a test case fails."),
				Required:    new(false),
				Type:        action_kit_api.ActionParameterTypeBoolean,
				Advanced:    new(true),
				Group:       new(groupRunSettings),
			},
		},
		Prepare: action_kit_api.MutatingEndpointReference{},
		Start:   action_kit_api.MutatingEndpointReference{},
		Status:  new(action_kit_api.MutatingEndpointReferenceWithCallInterval{}),
		Stop:    new(action_kit_api.MutatingEndpointReference{}),
	}
}

func (f PostmanAction) Prepare(ctx context.Context, state *PostmanState, raw action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	var request PostmanConfig
	if err := extconversion.Convert(raw.Config, &request); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the config", err)
	}

	collectionIds := raw.Target.Attributes["postman.collection.id"]
	if len(collectionIds) == 0 {
		return nil, extension_kit.ToError("No collection ID provided", nil)
	}
	if len(collectionIds) > 1 {
		return nil, extension_kit.ToError("More than one collection ID provided", nil)
	}
	var collectionId = collectionIds[0]

	// The agent bounds this call via the Request-Timeout header. Keep all Postman API work
	// inside a fraction of that budget so a slow Postman API is reported as such, instead of
	// running past the handler timeout and reaching the platform as an opaque 503 "Timeout".
	apiCtx, cancelApiCtx := PostmanApiContext(ctx)
	defer cancelApiCtx()

	workDir, err := os.MkdirTemp("", "steadybit-postman-*")
	if err != nil {
		return nil, extension_kit.ToError("Failed to create working directory", err)
	}
	state.WorkDir = workDir
	prepareSucceeded := false
	defer func() {
		if !prepareSucceeded {
			_ = os.RemoveAll(workDir)
		}
	}()

	collectionFile := filepath.Join(workDir, "collection.json")
	if err := DownloadCollection(apiCtx, collectionId, collectionFile); err != nil {
		return nil, extension_kit.ToError("Failed to download collection", err)
	}

	state.Command = []string{"newman", "run", collectionFile}

	if request.EnvironmentIdOrName != "" {
		environmentId, err := GetPostEnvironmentId(apiCtx, request.EnvironmentIdOrName)
		if err != nil {
			return nil, extension_kit.ToError("Failed to get environment ID", err)
		}
		environmentFile := filepath.Join(workDir, "environment.json")
		if err := DownloadEnvironment(apiCtx, environmentId, environmentFile); err != nil {
			return nil, extension_kit.ToError("Failed to download environment", err)
		}
		state.Command = append(state.Command, "--environment", environmentFile)
	}
	if request.Environment != nil {
		for _, value := range request.Environment {
			state.Command = append(state.Command, "--env-var")
			state.Command = append(state.Command, fmt.Sprintf("%s=%s", value["key"], value["value"]))
		}
	}
	if request.Verbose {
		state.Command = append(state.Command, "--verbose")
	}
	if request.Bail {
		state.Command = append(state.Command, "--bail")
	}
	if request.Timeout > 0 {
		state.Command = append(state.Command, "--timeout", fmt.Sprintf("%d", request.Timeout))
	}
	if request.TimeoutRequest > 0 {
		state.Command = append(state.Command, "--timeout-request", fmt.Sprintf("%d", request.TimeoutRequest))
	}

	state.Command = append(state.Command,
		"--reporters", "cli,json-summary,htmlextra",
		"--reporter-summary-json-export", filepath.Join(workDir, "result-summary.json"),
		"--reporter-htmlextra-export", filepath.Join(workDir, "result.html"),
		"--reporter-htmlextra-omitResponseBodies",
	)

	if request.Iterations > 1 {
		state.Command = append(state.Command, "-n", fmt.Sprintf("%d", request.Iterations))
	}
	log.Info().Msgf("Prepared action. Command: %s", secretArgs.Join(state.Command))
	prepareSucceeded = true
	return nil, nil
}

// secretArgs are the arguments carrying user values that may be secrets: "--env-var key=value" / "--global-var key=value".
var secretArgs = extmask.Args{Flags: []string{"--env-var", "--global-var"}}

// secretValues returns the values newman's output must not show: those of "--env-var" / "--global-var", and those of
// the environment's variables of type "secret". newman prints them e.g. in a URL, or with --verbose in the request
// headers and bodies, and every output line becomes a message in the execution log.
func secretValues(command []string) []string {
	values := secretArgs.Values(command)
	if i := slices.Index(command, "--environment"); i >= 0 && i+1 < len(command) {
		values = append(values, environmentSecrets(command[i+1])...)
	}
	return values
}

// environmentSecrets returns the values of the variables of type "secret" in a Postman environment file.
func environmentSecrets(environmentFile string) []string {
	content, err := os.ReadFile(environmentFile)
	if err != nil {
		log.Warn().Err(err).Msgf("Failed to read the environment to hide its secret values in the output")
		return nil
	}
	var environment struct {
		Values []struct {
			Value any    `json:"value"`
			Type  string `json:"type"`
		} `json:"values"`
	}
	if err := json.Unmarshal(content, &environment); err != nil {
		log.Warn().Err(err).Msgf("Failed to parse the environment to hide its secret values in the output")
		return nil
	}
	var values []string
	for _, v := range environment.Values {
		if value, ok := v.Value.(string); ok && v.Type == "secret" {
			values = append(values, value)
		}
	}
	return values
}

func (f PostmanAction) Start(_ context.Context, state *PostmanState) (*action_kit_api.StartResult, error) {
	log.Info().Msgf("Starting newman!")
	cmd := exec.Command(state.Command[0], state.Command[1:]...)
	cmdState := extcmd.NewCmdState(cmd)
	cmdState.MaskValues(secretValues(state.Command)...)
	state.CmdStateID = cmdState.Id
	err := cmd.Start()
	if err != nil {
		return nil, new(extension_kit.ToError("Failed to start command", err))
	}

	state.Pid = cmd.Process.Pid
	go func() {
		cmdErr := cmdState.Wait()
		if cmdErr != nil {
			log.Error().Msgf("Failed to execute postman action: %s", cmdErr)
		}
	}()
	log.Info().Msgf("Started extension-postman")

	state.Command = nil
	return nil, nil
}

func (f PostmanAction) Status(_ context.Context, state *PostmanState) (*action_kit_api.StatusResult, error) {
	log.Info().Msgf("Checking collection run status for %d\n", state.Pid)

	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		return nil, new(extension_kit.ToError("Failed to find command state", err))
	}

	var result action_kit_api.StatusResult

	// check if postman is still running
	exitCode := cmdState.ExitCode()
	if exitCode == -1 {
		log.Info().Msgf("Postman is still running")

		// An exit code of -1 means either "still running" or "terminated by a signal", so probe
		// the process to tell those apart.
		err = cmdState.Cmd.Process.Signal(syscall.Signal(0))
		if err != nil {
			log.Info().Msgf("Postman is not running anymore.")
			result.Error = &action_kit_api.ActionKitError{
				Status: extutil.Ptr(action_kit_api.Errored),
				Title:  "Postman process is not running anymore",
			}
			result.Completed = true
		} else {
			result.Completed = false
		}
	} else if exitCode == 0 {
		log.Info().Msgf("Postman run completed successfully")
		result.Completed = true
	} else {
		result.Error = &action_kit_api.ActionKitError{
			Status: extutil.Ptr(action_kit_api.Errored),
			Title:  fmt.Sprintf("Postman run failed with exit code %d", exitCode),
		}

		// check if summary file and try to check if it is a failure
		resultSummaryFileName := filepath.Join(state.WorkDir, "result-summary.json")
		_, err = os.Stat(resultSummaryFileName)
		if err == nil { // file exists
			byteValue, _ := os.ReadFile(resultSummaryFileName)
			var report NewmanJsonReport
			jsonErr := json.Unmarshal(byteValue, &report)
			if jsonErr != nil {
				return nil, new(extension_kit.ToError("Failed to parse report JSON", err))
			}
			if report.Run.Stats.Assertions != nil && report.Run.Stats.Assertions.Failed > 0 {
				result.Error = &action_kit_api.ActionKitError{
					Status: extutil.Ptr(action_kit_api.Failed),
					Title:  fmt.Sprintf("%d assertions failed", report.Run.Stats.Assertions.Failed),
				}
			} else if report.Run.Stats.Requests != nil && report.Run.Stats.Requests.Failed > 0 {
				result.Error = &action_kit_api.ActionKitError{
					Status: extutil.Ptr(action_kit_api.Failed),
					Title:  fmt.Sprintf("%d requests failed", report.Run.Stats.Requests.Failed),
				}
			}
		}

		result.Completed = true
	}

	messages := getStdOutMessages(cmdState.GetLines(false))
	log.Debug().Msgf("Returning %d messages", len(messages))

	result.Messages = new(messages)
	return &result, nil
}

func getStdOutMessages(lines []string) []action_kit_api.Message {
	messages := make([]action_kit_api.Message, 0)
	for _, line := range lines {
		messages = append(messages, action_kit_api.Message{
			Level:   extutil.Ptr(action_kit_api.Info),
			Message: line,
		})
	}
	return messages
}

func (f PostmanAction) Stop(_ context.Context, state *PostmanState) (*action_kit_api.StopResult, error) {
	// os.RemoveAll("") is a no-op, so this is safe even if Prepare never set WorkDir.
	defer func() {
		if rerr := os.RemoveAll(state.WorkDir); rerr != nil {
			log.Warn().Msgf("Failed to remove working directory %s: %s", state.WorkDir, rerr)
		}
	}()

	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		return nil, new(extension_kit.ToError("Failed to find command state", err))
	}
	extcmd.RemoveCmdState(state.CmdStateID)

	// kill postman if it is still running
	var pid = state.Pid
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil, new(extension_kit.ToError("Failed to find process", err))
	}
	_ = process.Kill()

	// read Stout and Stderr and send it as Messages
	messages := getStdOutMessages(cmdState.GetLines(true))

	// read return code and send it as Message
	exitCode := cmdState.ExitCode()
	if exitCode != 0 && exitCode != -1 {
		messages = append(messages, action_kit_api.Message{
			Level:   extutil.Ptr(action_kit_api.Error),
			Message: fmt.Sprintf("Postman run failed with exit code %d", exitCode),
		})
	}

	var summaryFileContent string
	var htmlResultFileContent string

	artifacts := make([]action_kit_api.Artifact, 0)

	// check if summary file exists and send it as artifact
	resultSummaryFileName := filepath.Join(state.WorkDir, "result-summary.json")
	_, err = os.Stat(resultSummaryFileName)

	if err == nil { // file exists
		summaryFileContent, err = extfile.File2Base64(resultSummaryFileName)
		if err != nil {
			return nil, new(extension_kit.ToError("Failed to open summaryFileContent file", err))
		}
		artifacts = append(artifacts, action_kit_api.Artifact{
			Label: "$(experimentKey)_$(executionId)_postman.json",
			Data:  summaryFileContent,
		})
	}

	// check if html result file exists and send it as artifact
	resultFileName := filepath.Join(state.WorkDir, "result.html")
	_, err = os.Stat(resultFileName)

	if err == nil { // file exists
		htmlResultFileContent, err = extfile.File2Base64(resultFileName)
		if err != nil {
			return nil, new(extension_kit.ToError("Failed to open htmlResultFileContent file", err))
		}
		artifacts = append(artifacts, action_kit_api.Artifact{
			Label: "$(experimentKey)_$(executionId)_postman.html",
			Data:  htmlResultFileContent,
		})
	}

	log.Debug().Msgf("Returning %d messages", len(messages))
	return &action_kit_api.StopResult{
		Artifacts: new(artifacts),
		Messages:  new(messages),
	}, nil
}

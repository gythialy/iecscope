---
verify: go test ./... -count=1
---

# 验收映射 · feature → flow step → 测试

> 生成自 `docs/design/contract.json`（74 feature；F9.4 为编号空缺）。入口与驱动的对应以契约 `flows[].steps[]` 为准。

| F-ID | flow.step | 测试 |
| ---- | --------- | ---- |
| F1.1 | S2.2 | TestConnectShowsEndpoint |
| F1.2 | S23.1 | TestSelfSignedCertRefused |
| F1.2 | S23.2 | TestTlsVerifyOffConnects |
| F1.3 | S10.1 | TestWizardShowsSerialFields |
| F1.3 | S10.2 | TestSerialDeviceSelected |
| F1.3 | S10.3 | TestSerialSummary |
| F1.3 | S10.4 | TestSerialSessionReady |
| F1.4 | S22.1 | TestParamKZeroRefused |
| F1.4 | S22.2 | TestCotSizeChangesFrameLength |
| F1.5 | S22.3 | TestProfileSetSurvivesRestart |
| F1.5 | S22.4 | TestDeletingActiveSetRefused |
| F1.6 | S2.1 | TestConnectDisablesAction |
| F1.7 | S23.3 | TestAutoReconnectRestoresSession |
| F2.1 | S19.1 | TestLedgerAppendsRows |
| F2.1 | S19.6 | TestLedgerKeepsItsColumnsAndDropsTheInspectorWhenNarrow |
| F2.2 | S30.1 | TestUnknownTypeRowShowsHexId |
| F2.3 | S19.2 | TestPauseCountsThenInserts |
| F2.4 | S19.3 | TestCopySelectedRowsAsHex |
| F2.6 | S19.4 | TestFilterByCaAndIoa |
| F2.7 | S19.5 | TestLedgerCeilingDropsOldest |
| F2.8 | S18.1 | TestRecordingWritesCapture |
| F2.9 | S18.2 | TestReplayFrameCountMatches |
| F2.9 | S18.3 | TestCommandRefusedDuringReplay |
| F3.1 | S17.1 | TestFrameDetailLinkLayer |
| F3.2 | S17.2 | TestFrameDetailAsduHeader |
| F3.3 | S17.3 | TestFrameDetailObjectExpands |
| F3.4 | S15.1 | TestComparePanelRendersTheColumns |
| F3.4 | S15.2 | TestCompareMarksOnlyTheFieldThatDiffers |
| F3.4 | S15.3 | TestCompareLimitIsFour |
| F3.4 | S17.5 | TestCompareMarksOnlyDiff |
| F3.5 | S17.4 | TestAdHocHexDissects |
| F4.1 | S2.3 | TestInterrogateShowsPending |
| F4.1 | S2.4 | TestInterrogateAckThenObjects |
| F4.1 | S2.5 | TestInterrogateTerminalSummary |
| F4.1 | S10.5 | TestSerialInterrogation |
| F4.2 | S3.1 | TestReadPointFallsBackToSent |
| F4.3 | S20.1 | TestClockSyncConverges |
| F4.3 | S20.2 | TestClockReadShowsDeviation |
| F4.4 | S3.2 | TestCommandDrawerPrefills |
| F4.4 | S3.5 | TestDrawerClosesKeepingValue |
| F4.5 | S3.3 | TestSelectThenExecuteGated |
| F4.6 | S14.15 | TestSendShowsProgress |
| F4.6 | S14.16 | TestSendSucceedsTurnsToDone |
| F4.6 | S14.17 | TestSendTimeoutTurnsToRetry |
| F4.6 | S3.4 | TestExecutePositiveConfirm |
| F4.7 | S21.1 | TestCounterInterrogationSums |
| F4.8 | S21.2 | TestParameterWriteReadBack |
| F4.8 | S21.3 | TestParameterActivation |
| F4.9 | S21.4 | TestReverseMonitoringSend |
| F4.11 | S21.5 | TestManualHexByteExact |
| F5.1 | S8.1 | TestPointsGroupedByTypeBlock |
| F5.2 | S30.2 | TestSameValueTenTimesCount10 |
| F5.3 | S30.3 | TestCsvExportFourLines |
| F5.3 | S30.4 | TestCsvExportUnwritableExplicit |
| F5.4 | S4.3 | TestMasterWritePinsPoint |
| F5.4 | S11.1 | TestForcePinsValue |
| F5.4 | S11.2 | TestForceDiBoolean |
| F5.4 | S11.3 | TestForceReleased |
| F5.5 | S8.2 | TestPointTableSavedFromInterrogation |
| F5.5 | S8.3 | TestWizardImportsPointTable |
| F5.5 | S8.4 | TestPointsMarkUnknownIOA |
| F5.5 | S8.5 | TestCsvImportRejectsBadType |
| F6.1 | S24.1 | TestDirectoryReadListsEntries |
| F6.2 | S24.2 | TestDownloadChecksumMatches |
| F6.3 | S24.3 | TestUploadRefusalShowsCause |
| F6.3 | S24.4 | TestUploadVisibleInDirectory |
| F7.1 | S25.1 | TestStandbyTakesOver |
| F7.1 | S25.2 | TestBothPlanesDownFails |
| F8.1 | S26.1 | TestPlanSyntaxErrorBeforeRun |
| F8.1 | S26.2 | TestPlanStopsAtFailedAssertion |
| F8.2 | S26.3 | TestPlanCliExitZero |
| F8.2 | S26.4 | TestPlanCliBadArgsExit2 |
| F9.1 | S14.10 | TestViewSegmentSwitches |
| F9.1 | S14.14 | TestToolbarOverflowAtNarrowWidth |
| F9.2 | S14.7 | TestLiveConnShowsPulse |
| F9.2 | S14.8 | TestIdleConnStopsPulse |
| F9.3 | S14.12 | TestSidebarDragResizes |
| F9.3 | S14.13 | TestSidebarDoubleClickResetsWidth |
| F9.5 | S29.1 | TestLanguageSwitchNoResidue |
| F9.6 | S29.2 | TestFifthMasterRefusedAtCeiling |
| F9.6 | S29.3 | TestDataRootAffectsNewOnly |
| F9.7 | S12.1 | TestInstanceDirChanged |
| F9.8 | S29.4 | TestProtocolErrorInAppLog |
| F9.8 | S29.5 | TestLogRotationKeepsBoundedFiles |
| F9.9 | S14.9 | TestReducedMotionStopsPulse |
| F10.1 | S4.1 | TestOutstationTracksMasterCount |
| F10.1 | S4.2 | TestOutstationAnswersPerTypeBlock |
| F10.1 | S4.4 | TestMasterDisconnectKeepsOthers |
| F10.2 | S27.1 | TestPatrolLogsOnlyFailures |
| F10.2 | S27.2 | TestPatrolReconnectsAfterRestart |
| F11.1 | （noDesign / 无步骤） | — |
| F11.2 | （noDesign / 无步骤） | — |
| F11.3 | （noDesign / 无步骤） | — |
| F11.4 | （noDesign / 无步骤） | — |
| F11.5 | （noDesign / 无步骤） | — |
| F11.6 | （noDesign / 无步骤） | — |
| F11.7 | （noDesign / 无步骤） | — |
| F11.8 | （noDesign / 无步骤） | — |
| F11.9 | （noDesign / 无步骤） | — |
| F11.10 | （noDesign / 无步骤） | — |
| F11.12 | S28.1 | TestWrongToken401NoToolRuns |
| F11.13 | S28.2 | TestAgentSwitchStartsOwnWorkspace |
| F11.13 | S28.3 | TestAgentLedgerFillsWindowUnchanged |
| F11.13 | S28.4 | TestAgentCommandResultLine |
| F12.1 | S1.5 | TestSaveStartsInstance |
| F12.1 | S13.1 | TestInstanceRowOpensWorkspaceOnClick |
| F12.1 | S14.1 | TestSidebarRowActionsAppearOnHover |
| F12.1 | S14.2 | TestSidebarRowActionsHideWhenLeft |
| F12.1 | S14.3 | TestConnRowActionsAppearOnHover |
| F12.1 | S14.4 | TestSidebarMetaYieldsOnHover |
| F12.1 | S14.5 | TestSidebarRowContextMenuOpens |
| F12.1 | S14.6 | TestDeleteAsksForConfirmation |
| F12.1 | S14.11 | TestHoverStopStopsInstance |
| F12.1 | S12.2 | TestRestartRestoresIdle |
| F12.2 | S1.6 | TestTwoOutstationsRunIndependently |
| F12.4 | S1.1 | TestWizardOpensFromEmptyList |
| F12.4 | S1.2 | TestWizardRoleBranchesFields |
| F12.5 | S1.7 | TestDuplicateInstanceStartsWithEmptyLedger |
| F13.1 | S6.1 | TestDatasetEditorAddsBlock |
| F13.1 | S16.1 | TestRetypeBlockKeepsTheNamesItStillCovers |
| F13.1 | S16.2 | TestInitialValueRefusedInPlace |
| F13.2 | S5.1 | TestStartRunsRules |
| F13.2 | S5.2 | TestRuleTicksEmitSpontaneous |
| F13.2 | S6.2 | TestDatasetRuleBatch |
| F13.2 | S16.3 | TestBlockRuleTouchesOnlyItsOwnBlock |
| F13.3 | S6.3 | TestDatasetSavedToLibrary |
| F13.4 | S1.4 | TestWizardSummaryCountsBlocks |
| F13.4 | S6.4 | TestDatasetCopyNotFollowed |
| F13.6 | S30.5 | TestIllegalTypeForCategoryRefused |
| F13.6 | S30.6 | TestInterleavedTypeSaveRefused |
| F14.1 | S7.1 | TestProfileAppliedToInstance |
| F14.1 | S7.3 | TestProfileAppliedAfterPortFix |
| F14.2 | S1.3 | TestPortHintShowsFree |
| F14.2 | S7.2 | TestPortConflictRejectedInline |

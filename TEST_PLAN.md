# Comprehensive Unit Test Plan for ClickHouse Keeper Config Controller

## Overview
This document outlines the complete unit test suite for the ClickHouse Keeper Config controller components.

---

## File 1: `internal/controller/configmap.go`

### Functions to Test:
1. `configMapController.CreateOrUpdate(ctx context.Context) error`
2. `configMapController.isValidOwnerReference() bool`

---

### Test Case List for `isValidOwnerReference()`

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestIsValidOwnerReference_Valid` | Happy Path | Returns true when owner reference is exactly correct |
| `TestIsValidOwnerReference_NoOwnerReferences` | Edge Case | Returns false when ConfigMap has no owner references |
| `TestIsValidOwnerReference_MultipleOwnerReferences` | Edge Case | Returns false when ConfigMap has multiple owner references |
| `TestIsValidOwnerReference_NilController` | Edge Case | Returns false when controller flag is nil |
| `TestIsValidOwnerReference_NotController` | Edge Case | Returns false when controller flag is false |
| `TestIsValidOwnerReference_WrongAPIVersion` | Error Case | Returns false when APIVersion doesn't match |
| `TestIsValidOwnerReference_WrongKind` | Error Case | Returns false when Kind doesn't match |
| `TestIsValidOwnerReference_WrongName` | Error Case | Returns false when Name doesn't match |
| `TestIsValidOwnerReference_WrongUID` | Error Case | Returns false when UID doesn't match |

---

### Test Case List for `CreateOrUpdate()`

#### Phase: Created (ConfigMap Creation)

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestCreateOrUpdate_PhaseCreated_Success` | Happy Path | Successfully creates ConfigMap, sets controller ref, updates status to Ready |
| `TestCreateOrUpdate_PhaseCreated_NilConfigMap` | Error Case | Returns error when configMap field is nil |
| `TestCreateOrUpdate_PhaseCreated_SetBinaryDataFails` | Error Case | Returns error when SetOrUpdateKeeperConfigMapBinaryData fails |
| `TestCreateOrUpdate_PhaseCreated_SetControllerReferenceFails` | Error Case | Returns error when SetControllerReference fails |
| `TestCreateOrUpdate_PhaseCreated_CreateFails` | Error Case | Returns error when client.Create fails |
| `TestCreateOrUpdate_PhaseCreated_LabelsAndAnnotationsSet` | Happy Path | Verifies labels (including managed-by) and annotations are correctly set |
| `TestCreateOrUpdate_PhaseCreated_ImmutableFlagSet` | Happy Path | Verifies ConfigMap is marked as immutable |

#### Phase: Unsynced (ConfigMap Update)

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestCreateOrUpdate_PhaseUnsynced_Success` | Happy Path | Successfully updates ConfigMap, updates status to Ready |
| `TestCreateOrUpdate_PhaseUnsynced_InvalidOwnerReference` | Error Case | Returns error when owner reference validation fails |
| `TestCreateOrUpdate_PhaseUnsynced_UpdateFails` | Error Case | Returns error when client.Update fails |
| `TestCreateOrUpdate_PhaseUnsynced_LabelsUpdated` | Happy Path | Verifies labels are merged and updated correctly |
| `TestCreateOrUpdate_PhaseUnsynced_AnnotationsUpdated` | Happy Path | Verifies annotations (excluding kubectl.kubernetes.io) are merged |

#### Phase: Ready

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestCreateOrUpdate_PhaseReady_NoOp` | Happy Path | Does nothing and returns nil when phase is Ready |

#### Unknown Phase

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestCreateOrUpdate_UnknownPhase_ReturnsError` | Error Case | Returns error when phase is unknown |

---

## File 2: `internal/controller/clickhousekeeperconfig_controller.go`

### Functions to Test:
1. `ClickHouseKeeperConfigReconciler.Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error)`
2. `ClickHouseKeeperConfigReconciler.reconcileConfigMap(ctx context.Context, chkc *clickhousev1alpha1.ClickHouseKeeperConfig) (bool, error)`
3. `ClickHouseKeeperConfigReconciler.detectConfigMapDrift(cm *corev1.ConfigMap, chkc *clickhousev1alpha1.ClickHouseKeeperConfig) bool`

---

### Test Case List for `detectConfigMapDrift()`

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestDetectConfigMapDrift_NoDrift` | Happy Path | Returns false when everything is intact |
| `TestDetectConfigMapDrift_ImmutableNil` | Drift | Returns true when Immutable field is nil |
| `TestDetectConfigMapDrift_ImmutableFalse` | Drift | Returns true when Immutable is false |
| `TestDetectConfigMapDrift_LabelsNil` | Drift | Returns true when Labels map is nil |
| `TestDetectConfigMapDrift_ManagedByLabelMissing` | Drift | Returns true when managed-by label is missing |
| `TestDetectConfigMapDrift_ManagedByLabelWrong` | Drift | Returns true when managed-by label has wrong value |
| `TestDetectConfigMapDrift_AnnotationsNil` | Drift | Returns true when Annotations map is nil |
| `TestDetectConfigMapDrift_LastAppliedAnnotationMissing` | Drift | Returns true when last-applied annotation is missing |
| `TestDetectConfigMapDrift_LastAppliedAnnotationWrong` | Drift | Returns true when last-applied annotation has wrong UID |

---

### Test Case List for `reconcileConfigMap()`

#### Scenario: ConfigMap doesn't exist (needs creation)

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcileConfigMap_ConfigMapNotFound_CreatesNew` | Happy Path | ConfigMap not found → sets phase Created, creates new |
| `TestReconcileConfigMap_ConfigMapNameEmpty_UsesChkcName` | Edge Case | When ConfigMapName is empty, uses chkc.Name |
| `TestReconcileConfigMap_GetConfigMapError_ReturnsError` | Error Case | When Get() returns non-NotFound error, returns it |

#### Scenario: ConfigMap exists but not owned by us

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcileConfigMap_ConfigMapExists_NotOwned_CreatesNewWithRandomName` | Happy Path | Existing ConfigMap not owned → creates new with random suffix |

#### Scenario: ConfigMap exists and is owned - Drift Detection

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcileConfigMap_DriftDetected_ReferenceCountZero_Updates` | Happy Path | Drift detected, refCount=0 → sets Unsynced and updates |
| `TestReconcileConfigMap_DriftDetected_ReferenceCountNonZero_SetsUnsynced` | Edge Case | Drift detected, refCount>0 → sets Unsynced phase, returns done=true |
| `TestReconcileConfigMap_DriftDetected_StatusUpdateFails_ReturnsError` | Error Case | Drift with refCount>0, but Status.Update fails → returns error |

#### Scenario: ConfigMap exists and is owned - No Drift, Spec Comparison

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcileConfigMap_NoDrift_SpecEqual_ReturnsFalseNil` | Happy Path | No drift, spec matches → (false, nil) |
| `TestReconcileConfigMap_NoDrift_SpecDifferent_ReferenceCountZero_Updates` | Happy Path | Spec different, refCount=0 → sets Unsynced and updates |
| `TestReconcileConfigMap_NoDrift_SpecDifferent_ReferenceCountNonZero_SetsUnsynced` | Edge Case | Spec different, refCount>0 → sets Unsynced, returns done=true |
| `TestReconcileConfigMap_CompareSpecFails_ReturnsError` | Error Case | CompareKeeperConfigSpecAndConfigMap fails → returns error |
| `TestReconcileConfigMap_SpecDifferent_StatusUpdateFails_ReturnsError` | Error Case | refCount>0, but Status.Update fails → returns error |

#### Scenario: CreateOrUpdate Execution

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcileConfigMap_CreateOrUpdate_Success` | Happy Path | cmc.CreateOrUpdate succeeds → updates ConfigMapName if needed |
| `TestReconcileConfigMap_CreateOrUpdate_Fails_ReturnsError` | Error Case | cmc.CreateOrUpdate fails → returns error |

---

### Test Case List for `Reconcile()`

| Test Case Name | Type | What It Validates |
|----------------|------|--------------------|
| `TestReconcile_ChkcNotFound_ReturnsOK` | Happy Path | ClickHouseKeeperConfig not found → returns OK |
| `TestReconcile_GetChkcFails_ReturnsFailed` | Error Case | Get() fails (not NotFound) → returns Failed |
| `TestReconcile_ChkcBeingDeleted_ReturnsOK` | Edge Case | DeletionTimestamp set → returns OK |
| `TestReconcile_ListChkFails_ReturnsFailed` | Error Case | List ClickHouseKeeper fails → returns Failed |
| `TestReconcile_ReferenceCountUpdated` | Happy Path | chkc.Status.ReferenceCount is set to len(chkList.Items) |
| `TestReconcile_ReconcileConfigMapDone_ErrNil_ReturnsOK` | Happy Path | reconcileConfigMap returns (done=true, err=nil) → returns OK |
| `TestReconcile_ReconcileConfigMapDone_ErrNonNil_ReturnsFailed` | Error Case | reconcileConfigMap returns (done=true, err=non-nil) → returns Failed |
| `TestReconcile_StatusUpdateFails_ReturnsFailed` | Error Case | Status.Update fails → returns Failed |
| `TestReconcile_Success_Path` | Happy Path | Full successful reconciliation flow |

---

## Key Test Focus Areas

### 1. ConfigMap Creation
- ✓ Correct metadata (name, namespace)
- ✓ Labels merged (chkc.Labels + extraLabels + managed-by)
- ✓ Annotations merged (chkc.Annotations - kubectl.kubernetes.io + extraAnnotations + last-applied)
- ✓ BinaryData contains base64 JSON
- ✓ Data contains XML
- ✓ Immutable flag = true
- ✓ Controller reference set correctly
- ✓ Status updated (ConfigMapName, LastSyncedTime, Phase=Ready)

### 2. ConfigMap Update (referenceCount == 0)
- ✓ Owner reference validated before update
- ✓ Labels/annotations refreshed
- ✓ BinaryData and Data updated
- ✓ Status updated to Ready

### 3. ConfigMap Cannot Update (referenceCount > 0)
- ✓ Only status.Phase set to Unsynced
- ✓ ConfigMap NOT modified
- ✓ Status update returns done=true

### 4. Owner Reference Validation
- ✓ Exactly one owner reference
- ✓ Controller flag = true
- ✓ Correct APIVersion, Kind, Name, UID

### 5. Drift Detection
- ✓ Immutable flag changed
- ✓ managed-by label missing/wrong
- ✓ last-applied annotation missing/wrong

### 6. XML vs JSON Comparison
- ✓ Both formats must match spec
- ✓ If either differs, not equal

### 7. Status Phase Transitions
- ✓ Created → Ready (after successful create)
- ✓ Unsynced → Ready (after successful update)
- ✓ Ready → Unsynced (when drift/spec change with refCount>0)

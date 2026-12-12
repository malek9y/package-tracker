# Package Tracker on OpenShift

React frontend (nginx), Go backend and MongoDB.

## Required tools
- An OpenShift cluster (Red Hat Developer Sandbox)
- OpenShift CLI (`oc`)
- Git
- OpenShift Pipelines 

## Run (Windows PowerShell, from the project folder)

1. Log in: in the web console click your name > **Copy login command**, then paste it.
2. Create the secret (use your own values, letters and numbers only):

```powershell
$root = "RootPass123"
$app  = "AppPass123"
oc create secret generic tracker-secrets `
  --from-literal=MONGO_INITDB_ROOT_USERNAME=admin `
  --from-literal=MONGO_INITDB_ROOT_PASSWORD=$root `
  --from-literal=mongo_app_password=$app `
  --from-literal="MONGO_URI=mongodb://tracker_app:$($app)@database:27017/package_tracker?authSource=package_tracker" `
  --from-literal=JWT_SECRET=replace-with-a-long-random-text
```

3. Deploy and wait until all pods are Running:

```powershell
oc apply -f openshift/
oc get pods -w
```

4. Get the public URL and allow it in the backend:

```powershell
$url = "https://" + (oc get route tracker -o jsonpath="{.spec.host}")
oc set env deployment/backend CORS_ORIGIN=$url
$url
```

## What each object does
- **Secret**: passwords and keys
- **PersistentVolumeClaim**: keeps database data when the pod restarts
- **Deployment**: runs and restarts the pods
- **Service**: internal name (`database`, `backend`, `frontend`)
- **Route**: public HTTPS address

## GUI and CLI equivalents
| Web console | CLI |
|---|---|
| Import YAML (+) | `oc apply -f file.yaml` |
| Pod logs tab | `oc logs deployment/backend` |
| Events | `oc get events` |
| Create Route | `oc create route edge tracker --service=frontend` |

## Bonus 1: Source-to-Image (backend)
Push the code to a public GitHub repository and put the URL in `s2i/backend-s2i.yaml`.

```powershell
oc apply -f s2i/
oc logs -f bc/backend-s2i
oc get pods
```

To send the app's traffic to the S2I build:

```powershell
oc set selector service/backend app=backend-s2i
```

To switch back, run the same command with `app=backend`.

## Bonus 2: Pipeline
Put the GitHub URL in `pipeline/pipelinerun.yaml`, then:

```powershell
oc apply -f pipeline/pipeline.yaml
oc create -f pipeline/pipelinerun.yaml
```

Watch it in the console under **Pipelines**.

## Troubleshooting
```powershell
oc get pods
oc describe pod POD-NAME
oc logs POD-NAME
```
If we changed the database passwords after the first run, delete the data and start again:
`oc delete deployment database; oc delete pvc mongo-data; oc apply -f openshift/01-database.yaml`

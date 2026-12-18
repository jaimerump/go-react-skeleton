# Local-dev orchestrator. One command: `tilt up`.
#
# Compose describes the services; this Tiltfile orchestrates them for dev:
# it loads .env, derives per-instance ports, builds the images with live
# update (hot reload), and re-declares the boot order (Tilt ignores Compose
# depends_on conditions).

load('ext://dotenv', 'dotenv')
# Loads the existing .env. It does NOT regenerate it — that is a manual step
# (scripts/generate-env.sh) so `tilt up` can never clobber a hand-edited .env.
dotenv()

config.define_bool('no-localstack')   # reserved: the LocalStack overlay lands in #10
config.define_string('instance')      # isolated stack selector (or the INSTANCE env var)
cfg = config.parse()

no_localstack = cfg.get('no-localstack', False) or os.getenv('NO_LOCALSTACK', '') != ''
instance = int(cfg.get('instance', os.getenv('INSTANCE', '1')))

# --- Port formula: the single source of truth for per-instance host ports ----
# Sparse regime (increment 100): instance 1 -> 8000, instance 2 -> 8100, ...
port_increment = 100
port_offset = (instance - 1) * port_increment
db_port = 5432 + port_offset
api_port = 8000 + port_offset
web_port = 8080 + port_offset

os.environ['DB_PORT'] = str(db_port)
os.environ['API_PORT'] = str(api_port)
os.environ['WEB_PORT'] = str(web_port)

# Per-instance isolation: separate containers/volumes/networks + image names.
os.environ['COMPOSE_PROJECT_NAME'] = 'go-react-skeleton-' + str(instance)
image_suffix = '' if instance == 1 else '-' + str(instance)
api_image = 'skeleton-api' + image_suffix
web_image = 'skeleton-web' + image_suffix
os.environ['API_IMAGE'] = api_image
os.environ['WEB_IMAGE'] = web_image

# --- Compose services --------------------------------------------------------
compose_files = ['docker-compose.yaml']
# Issue #10 adds the LocalStack overlay here, gated on the flag:
#   if not no_localstack and os.path.exists('docker-compose.localstack.yaml'):
#       compose_files.append('docker-compose.localstack.yaml')
docker_compose(compose_files)

# --- Live-update image builds: sync source in, reinstall deps only on change -
docker_build(api_image, '.', dockerfile='Dockerfile', target='dev',
    only=['./api'],
    live_update=[
        sync('./api', '/app'),
        run('go mod download', trigger=['./api/go.mod', './api/go.sum']),
    ])

docker_build(web_image, './web', dockerfile='web/Dockerfile', target='dev',
    live_update=[
        sync('./web/src', '/app/src'),
        run('npm install', trigger=['./web/package.json', './web/package-lock.json']),
    ])

# --- Boot order (Tilt ignores Compose depends_on conditions) -----------------
dc_resource('migrations', resource_deps=['db'])
dc_resource('seeding', resource_deps=['migrations'])
dc_resource('api', resource_deps=['seeding'])
dc_resource('web', resource_deps=['api'])

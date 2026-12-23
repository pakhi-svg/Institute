# Freestyle job: institute-platform

Replace `devopschamma` with your Docker Hub username (here and in k8s/*.yaml).

## Before you start
- Plugins: Go, NodeJS. Add both under Manage Jenkins > Tools (Go 1.22+, Node 22).
- Docker on the Jenkins server:
  sudo yum install docker -y
  sudo systemctl enable --now docker
  sudo usermod -aG docker jenkins
  sudo systemctl restart jenkins
- Credentials:
  - GitHub: username + token
  - Docker Hub: username + access token
  - Kubeconfig: "Secret file". Never commit it to Git.
- kubectl installed on the Jenkins server.

## Job setup
- New Item > institute-platform > Freestyle project
- SCM: Git > repo HTTPS URL, credentials, branch */main
- Environment: set up Go; provide Node bin folder to PATH;
  "Use secret text(s) or file(s)":
  - Username and password (separated): DOCKER_USER, DOCKER_PASS
  - Secret file: KUBECONFIG

## Build steps (Execute shell)
Step 1 - build
  cd backend && go build -o app ./cmd/api
  cd ../frontend && npm ci && npm run build

Step 2 - unit tests
  cd backend && go test ./...
  cd ../frontend && npm test -- --run

Step 3 - docker build
  cd frontend
  docker build -t devopschamma/frontend:${BUILD_NUMBER} .
  cd ../backend
  docker build -t devopschamma/backend:${BUILD_NUMBER} .

Step 4 - docker push
  echo "$DOCKER_PASS" | docker login -u "$DOCKER_USER" --password-stdin
  docker push devopschamma/frontend:${BUILD_NUMBER}
  docker push devopschamma/backend:${BUILD_NUMBER}
  docker logout

Step 5 - deploy
  kubectl apply -f k8s/ns.yaml
  kubectl -n institute get secret postgres-secret || kubectl -n institute create secret generic postgres-secret --from-literal=password="$(openssl rand -hex 16)"
  kubectl apply -f k8s/postgres.yaml -f k8s/backend.yaml -f k8s/frontend.yaml
  kubectl -n institute set image deployment/frontend frontend=devopschamma/frontend:${BUILD_NUMBER}
  kubectl -n institute set image deployment/backend backend=devopschamma/backend:${BUILD_NUMBER}
  kubectl -n institute rollout status deployment/backend
  kubectl -n institute rollout status deployment/frontend

## Cluster (k3s on a separate EC2, large)
  sudo yum update -y
  curl -sfL https://get.k3s.io | sh -
  sudo cat /etc/rancher/k3s/k3s.yaml
Copy that file, change 127.0.0.1 to the k3s server IP, and upload it as the secret file.
Security group: 6443 (from the Jenkins server only), 30000-32767 (from your IP).
App URL: http://<k3s-ip>:30080

## Email (Post-build Actions > E-mail Notification)
Manage Jenkins > System: smtp.gmail.com, port 465 (SSL) or 587 (TLS), Gmail app password.

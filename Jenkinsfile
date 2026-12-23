pipeline {
    agent any

    tools {
        go 'Go-1.27'
        nodejs 'Node-26'
    }

    environment {
        IMAGE = 'pakhitri/dockerprac'
    }

    stages {
        stage('Build') {
            steps {
                sh 'cd backend && go build -o app ./cmd/api'
                sh 'cd frontend && npm ci && npm run build'
            }
        }

        stage('Unit Test') {
            steps {
                sh 'cd backend && go test ./...'
                sh 'cd frontend && npm test -- --run'
            }
        }

        stage('Docker Build') {
            steps {
                sh 'docker build -t $IMAGE:frontend-$BUILD_NUMBER ./frontend'
                sh 'docker build -t $IMAGE:backend-$BUILD_NUMBER ./backend'
            }
        }

        stage('Docker Push') {
            steps {
                withCredentials([usernamePassword(credentialsId: '3b4fedd8-09d2-443c-a3b6-ee5390079a27',
                        usernameVariable: 'DOCKER_USER', passwordVariable: 'DOCKER_PASS')]) {
                    sh '''
                        echo "$DOCKER_PASS" | docker login -u "$DOCKER_USER" --password-stdin
                        docker push $IMAGE:frontend-$BUILD_NUMBER
                        docker push $IMAGE:backend-$BUILD_NUMBER
                    '''
                }
            }
        }

        stage('Deploy') {
            steps {
                withCredentials([file(credentialsId: 'c7586400-aa47-4e0a-9345-ad24666ae71c', variable: 'KUBECONFIG')]) {
                    sh '''
                        sed "s/BUILD_TAG/$BUILD_NUMBER/g" k8s/deploy.yaml | kubectl apply -f -
                        kubectl -n institute rollout status deployment/backend --timeout=120s
                        kubectl -n institute rollout status deployment/frontend --timeout=120s
                    '''
                }
            }
        }
    }

    post {
        always {
            sh 'docker logout'
        }
    }
}

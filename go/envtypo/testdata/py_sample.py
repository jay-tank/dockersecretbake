import os

secret = os.environ["JWT_SECRET"]
api_key = os.environ.get("API_KEY")
region = os.getenv("AWS_REGION")

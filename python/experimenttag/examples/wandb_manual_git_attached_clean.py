"""Clean: git commit is captured manually and attached to the W&B config."""

import subprocess

import wandb


def train():
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode().strip()
    wandb.init(project="demo", settings=wandb.Settings(disable_git=True))
    wandb.config.update({"git_commit": commit})
    wandb.log({"accuracy": 0.94})


if __name__ == "__main__":
    train()

"""Create only machine-local files for a NEW installation. Run through ./school."""
import os
from pathlib import Path
import re
import secrets
import shutil
import sys

ROOT = Path(__file__).resolve().parents[1]
RT = ROOT / "runtime"
ENV = RT / ".env"
STATE = ROOT / "data/State"
MARKER = STATE / ".sophia-install"
LINKS = {
    "docker-compose.yml": "../src/docker-compose.yml",
    "compose.local.yaml": "templates/compose.local.yaml",
    "api.yaml": "templates/api.yaml",
}


def require(ok, message):
    if not ok:
        raise SystemExit(message)


def init(email):
    require(re.fullmatch(r"[A-Za-z0-9._+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}", email),
            "请提供有效的管理员邮箱：./school init your-email@example.org")
    require(not ENV.exists() and not STATE.exists() and not (RT / "config/config.yaml").exists(),
            "检测到已有配置或数据，未覆盖。请用原来的 runtime/.env 和 data/State。")
    require(not any(os.path.lexists(RT / name) for name in LINKS),
            "运行配置已存在，初始化已停止。")
    settings = (RT / "templates/settings.env").read_text().rstrip() + "\n"
    settings += f"WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL={email}\n"
    settings += f"SOPHIA_UID={os.getuid()}\nSOPHIA_GID={os.getgid()}\n"
    for name in ("SYSTEM_AES_KEY", "JWT_SECRET", "DB_PASSWORD", "REDIS_PASSWORD"):
        settings += f"{name}={secrets.token_hex(32)}\n"
    with ENV.open("x") as file:
        file.write(settings)
    for name, target in LINKS.items():
        (RT / name).symlink_to(target)
    (RT / "config").mkdir(exist_ok=True)
    shutil.copyfile(ROOT / "src/config/config.yaml", RT / "config/config.yaml")
    (RT / "disabled").mkdir(exist_ok=True)
    for directory in ("KnowledgeBase", "Database", "State"):
        (ROOT / "data" / directory).mkdir(exist_ok=True)
    for directory in ("postgres", "redis", "files", "docreader-auth"):
        (STATE / directory).mkdir()
    # The token is created as the current user and read by two container UIDs.
    (STATE / "docreader-auth").chmod(0o711)
    MARKER.write_text("ecnu-sophia-v1\n")
    print("本机初始化完成。请保管好 runtime/.env，勿提交或覆盖。")


def verify():
    require(MARKER.is_file() and ENV.is_file() and (RT / "config/config.yaml").is_file(),
            "没有完整的本机配置。新安装请先 ./school init <管理员邮箱>。")
    require(all((RT / name).is_file() for name in LINKS), "运行配置不完整。")
    require(all((STATE / name).is_dir() for name in ("postgres", "redis", "files", "docreader-auth")),
            "数据目录缺失，拒绝启动空库。")
    require((RT / "disabled").is_dir() and not any((RT / "disabled").iterdir()),
            "runtime/disabled 必须存在且为空。")
    require(not ENV.stat().st_mode & 0o077, "请先执行 chmod 600 runtime/.env")


if __name__ == "__main__":
    os.umask(0o077)
    if sys.argv[1] == "init":
        init(sys.argv[2])
    verify()
    if sys.argv[1] == "lock":
        text = ENV.read_text()
        if "DISABLE_REGISTRATION=false\n" in text:
            text = text.replace("DISABLE_REGISTRATION=false\n", "DISABLE_REGISTRATION=true\n")
            tmp = RT / ".env.locking"
            with tmp.open("x") as file:
                file.write(text)
            tmp.replace(ENV)
        require("DISABLE_REGISTRATION=true\n" in text, "请检查 runtime/.env 注册开关。")

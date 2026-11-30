"""FastAPI 依赖：从请求中解析当前登录用户。

两种模式：
- 单独运行（默认）：校验 Authorization 里的 JWT；
- 放在 Go 网关后面：网关已验签并透传 X-User-Id，这里直接信任。
"""

from fastapi import Depends, Header
from fastapi.security import OAuth2PasswordBearer
from sqlalchemy.orm import Session

from app.core.config import settings
from app.core.exceptions import UnauthorizedError
from app.core.security import decode_access_token
from app.database import get_db
from app.models import User

# auto_error=False：没带 token 时不要框架直接 401，交给下面统一判断
oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/users/login", auto_error=False)


def get_current_user(
    x_user_id: str | None = Header(default=None, alias="X-User-Id"),
    token: str | None = Depends(oauth2_scheme),
    db: Session = Depends(get_db),
) -> User:
    """优先信任网关透传的用户 id；否则走原来的 JWT 校验。"""
    if settings.TRUST_USER_ID_HEADER and x_user_id:
        try:
            user_id = int(x_user_id)
        except ValueError as exc:
            raise UnauthorizedError("X-User-Id 非法") from exc
        user = db.get(User, user_id)
        if user is None:
            raise UnauthorizedError("用户不存在")
        return user

    if not token:
        raise UnauthorizedError("未认证")

    subject = decode_access_token(token)
    try:
        user_id = int(subject)
    except ValueError as exc:
        raise UnauthorizedError("token 用户标识非法") from exc

    user = db.get(User, user_id)
    if user is None:
        raise UnauthorizedError("用户不存在")
    return user

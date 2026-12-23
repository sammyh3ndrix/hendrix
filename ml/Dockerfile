# syntax=docker/dockerfile:1
FROM python:3.13-slim AS build
ENV PIP_DISABLE_PIP_VERSION_CHECK=1
RUN python -m venv /venv
COPY pyproject.toml /src/
COPY service /src/service
RUN /venv/bin/pip install --no-cache-dir /src

# Runtime: patched OS packages, the venv, and no pip/setuptools (nothing installs at runtime).
FROM python:3.13-slim AS runtime
ARG VERSION=dev
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 HENDRIX_VERSION=$VERSION PATH=/venv/bin:$PATH
RUN apt-get update && apt-get -y upgrade && rm -rf /var/lib/apt/lists/* \
 && python -m pip uninstall -y pip setuptools 2>/dev/null; \
    rm -rf /usr/local/lib/python3.13/ensurepip /usr/local/lib/python3.13/site-packages/pip* \
 && useradd --create-home --uid 10001 app
COPY --from=build /venv /venv
RUN rm -rf /venv/lib/python3.13/site-packages/pip* /venv/bin/pip*
USER app
WORKDIR /home/app
EXPOSE 8000
CMD ["uvicorn", "hendrix_ml.app:app", "--host", "0.0.0.0", "--port", "8000"]

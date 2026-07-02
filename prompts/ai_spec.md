# NexusURL AI Engineering Specification

Version: 1.0

---

# PURPOSE

This document defines the AI subsystem for NexusURL.

The objective is NOT simply to build a prediction model.

The objective is to build an AI microservice that demonstrates real-world machine learning engineering practices.

The AI system should resemble production ML services used in companies such as

- Uber
- Stripe
- Databricks
- Google
- Netflix
- Cloudflare

Every design decision should prioritize

- Reproducibility
- Model Quality
- Explainability
- Versioning
- Automation
- Scalability

---

# ARCHITECTURE

The AI subsystem runs independently.

```

Analytics Database

↓

Feature Engineering

↓

Training Pipeline

↓

Model Evaluation

↓

Model Registry

↓

Inference Service

↓

REST API

↓

Dashboard

```

Never tightly couple the AI service with backend services.

Communication happens only through REST APIs.

---

# TECHNOLOGY STACK

Python 3.12

FastAPI

Pandas

NumPy

Scikit-Learn

XGBoost

Prophet

Joblib

MLflow

Pydantic

SQLAlchemy

Pytest

Docker

---

# DIRECTORY STRUCTURE

```

ai-service/

app/

api/

services/

models/

repositories/

database/

schemas/

config/

utils/

training/

evaluation/

feature_engineering/

model_registry/

tests/

saved_models/

notebooks/

Dockerfile

requirements.txt

README.md

```

---

# RESPONSIBILITIES

The AI service owns

- Feature Engineering
- Model Training
- Prediction
- Forecasting
- Anomaly Detection
- Evaluation
- Model Registry
- Scheduled Retraining

Nothing else.

---

# FEATURE ENGINEERING

The AI model should never train directly on raw click events.

Instead, generate engineered features.

Time Features

- Hour
- Day
- Week
- Month
- Quarter
- Weekend
- Holiday

Traffic Features

- Rolling Mean
- Rolling Std
- Moving Average
- Exponential Moving Average
- Growth Rate
- Click Velocity

Lag Features

Lag-1

Lag-3

Lag-7

Lag-30

Behavior Features

Browser Diversity

Country Diversity

Referrer Entropy

Repeat Visitor Ratio

Device Diversity

---

# DATA CLEANING

Implement

Missing Value Handling

Duplicate Removal

Outlier Detection

Feature Scaling

Categorical Encoding

Date Parsing

Invalid Record Removal

Never train on dirty data.

---

# TRAINING PIPELINE

Training pipeline

```

Load Dataset

↓

Validate Dataset

↓

Clean Dataset

↓

Generate Features

↓

Train Models

↓

Evaluate Models

↓

Compare Metrics

↓

Choose Best Model

↓

Persist Model

↓

Version Model

```

---

# MODELS

Train all three.

RandomForestRegressor

XGBoostRegressor

Prophet

Compare.

Select best.

Never assume one model is best.

---

# EVALUATION

Metrics

RMSE

MAE

MAPE

R²

Training Time

Inference Time

Memory Usage

Model Size

Every model evaluation should be persisted.

---

# MODEL REGISTRY

Every model must have

Model ID

Version

Algorithm

Training Date

Training Dataset

RMSE

MAE

MAPE

R²

Feature Count

Git Commit Hash

Never overwrite models.

Always create a new version.

---

# MODEL STORAGE

Persist

Joblib

Metadata

PostgreSQL

Model files

saved_models/

Never retrain during inference.

---

# INFERENCE

The inference service

Loads latest production model

Validates request

Generates prediction

Returns confidence

Logs latency

Never retrain here.

---

# API ENDPOINTS

GET

/prediction/{url_id}

Returns

Predicted Clicks

Confidence

Model Version

---

GET

/forecast/{url_id}

Returns

7

14

30 Day Forecast

---

GET

/anomaly/{url_id}

Returns

Anomaly Score

Severity

Reason

---

POST

/train

Starts retraining.

---

GET

/models

Returns

Model History

Metrics

---

POST

/promote-model/{version}

Promotes model to production.

---

# ANOMALY DETECTION

Train

Isolation Forest

DBSCAN

One-Class SVM

Compare

Precision

Recall

False Positive Rate

Choose best.

---

# EXPLAINABILITY

Generate

Feature Importance

Permutation Importance

SHAP Values (optional)

Dashboard should visualize

Top Features

Prediction Confidence

Model Version

---

# SCHEDULER

Hourly

Prediction Refresh

Daily

Feature Generation

Weekly

Model Retraining

Monthly

Archive Models

---

# MODEL VERSIONING

Never overwrite

current_model.pkl

Instead

```

saved_models/

v1/

v2/

v3/

```

Each version stores

Model

Metrics

Training Metadata

Configuration

---

# MONITORING

Expose

```

/metrics

```

Track

Prediction Count

Inference Latency

Training Time

Prediction Errors

Active Model

Memory Usage

CPU Usage

---

# LOGGING

Every prediction

Logs

Prediction ID

Model Version

Latency

User

URL ID

Prediction

Confidence

Never log raw datasets.

---

# TESTING

Unit Tests

Feature Engineering

Training

Inference

Evaluation

Integration Tests

Database

Prediction API

Scheduler

Coverage

85%+

---

# FUTURE IMPROVEMENTS

Keep architecture extensible for

LSTM

Transformer

Temporal Fusion Transformer

PyTorch

ONNX

GPU Inference

Online Learning

Feature Store

Vector Database

Streaming Predictions

MLflow Registry

Kubeflow

Ray

Distributed Training

---

# DEFINITION OF DONE

The AI subsystem is complete only when

✓ Feature engineering pipeline implemented

✓ Multiple models benchmarked

✓ Best model automatically selected

✓ Models versioned

✓ Prediction API operational

✓ Anomaly detection operational

✓ Evaluation metrics persisted

✓ Scheduled retraining working

✓ Monitoring integrated

✓ Tests passing

✓ Docker container builds successfully

✓ Documentation updated

The AI subsystem should demonstrate production ML engineering rather than a simple machine learning script.
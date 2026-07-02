# NexusURL Frontend Engineering Specification

Version: 1.0

---

# PURPOSE

The frontend should look and behave like a modern SaaS platform.

Do NOT generate a simple CRUD interface.

Do NOT use generic admin templates.

The application should feel comparable to

- Vercel
- Stripe Dashboard
- Supabase
- Grafana Cloud
- Clerk
- Railway
- PlanetScale

The objective is to demonstrate frontend engineering skills alongside backend engineering.

---

# TECHNOLOGY STACK

Framework

React 19

Language

TypeScript

Build Tool

Vite

Styling

TailwindCSS

Component Library

shadcn/ui

Icons

Lucide React

Charts

Recharts

Data Fetching

TanStack Query

Routing

React Router

Forms

React Hook Form

Validation

Zod

Tables

TanStack Table

Notifications

Sonner

Animation

Framer Motion

HTTP

Axios

Authentication

JWT

Theme

next-themes (or equivalent)

Testing

Vitest

Playwright

---

# DESIGN PHILOSOPHY

The interface should prioritize

Professionalism

Minimalism

Accessibility

Responsiveness

Fast Navigation

Consistency

Every screen should have

Whitespace

Rounded Cards

Proper Typography

Animations

Skeleton Loaders

Empty States

Error States

Hover Effects

Transitions

---

# COLOR SYSTEM

Use neutral colors.

Accent

Blue

Success

Green

Warning

Orange

Danger

Red

Background

Gray/Slate

Support

Dark Mode

Light Mode

System Theme

---

# DIRECTORY STRUCTURE

dashboard/

src/

components/

pages/

layouts/

hooks/

contexts/

services/

types/

constants/

utils/

assets/

styles/

routes/

providers/

tests/

App.tsx

main.tsx

---

# APPLICATION LAYOUT

```
+-------------------------------------------------------+
| Navbar                                                 |
+----------------------+--------------------------------+
| Sidebar              | Main Content                   |
|                      |                                |
| Dashboard            | Analytics Cards               |
| URLs                 | Graphs                        |
| Predictions          | Recent URLs                   |
| AI                   | Heatmaps                      |
| Settings             | Activity Feed                 |
| Admin                |                               |
+----------------------+--------------------------------+
```

---

# NAVIGATION

Sidebar

Dashboard

URLs

Analytics

Predictions

Anomalies

Organizations

API Keys

Settings

Admin

Help

Documentation

---

Top Navigation

Search

Notifications

Theme Toggle

Profile Menu

Organization Switcher

---

# AUTHENTICATION PAGES

Login

Email

Password

Forgot Password

Remember Me

Google OAuth (future)

---

Register

Name

Email

Password

Confirm Password

---

Forgot Password

Email

---

Reset Password

Password

Confirm Password

---

# DASHBOARD

Landing page after login.

Cards

Total URLs

Today's Clicks

Monthly Clicks

Prediction Accuracy

Cache Hit Ratio

Active Users

Top Referrer

Average Latency

---

Charts

Traffic

Clicks

Countries

Browser Usage

Device Usage

Prediction Trend

Top URLs

Hourly Heatmap

---

Recent Activity

Recent URLs

Recent Predictions

Recent Alerts

---

# URL MANAGEMENT

Table

Columns

Original URL

Short URL

Alias

Created

Clicks

Status

Actions

Features

Search

Pagination

Sorting

Filtering

Bulk Delete

Bulk Export

Bulk Archive

---

Create URL

Modal

Fields

Destination URL

Alias

Expiration

Private

Password

Generate QR

Submit

---

Actions

Copy URL

Open URL

Download QR

Edit

Delete

Archive

View Analytics

---

# ANALYTICS PAGE

Charts

Daily Clicks

Monthly Clicks

Weekly Clicks

Country Map

Browser Pie Chart

Device Pie Chart

Referrer Bar Chart

Latency Graph

Top Performing URLs

Date Filters

Export CSV

Export PDF (future)

---

# AI PAGE

Prediction Cards

Today's Prediction

7 Day Forecast

30 Day Forecast

Model Version

Prediction Confidence

Charts

Forecast Line Chart

Anomaly Timeline

Feature Importance

Model Metrics

Prediction History

Buttons

Retrain Model

Refresh Prediction

Compare Models

---

# ANOMALIES PAGE

Table

Time

Severity

Reason

Affected URL

Score

Status

Filters

Severity

Date

URL

Status

---

# ORGANIZATIONS

Create Organization

Invite Members

Roles

Permissions

Remove Members

API Usage

Quota

---

# SETTINGS

Profile

Password

Notifications

API Keys

Theme

Language (future)

Timezone

Danger Zone

Delete Account

---

# ADMIN PAGE

Users

Organizations

Top URLs

System Metrics

Kafka Status

Redis Status

Database Status

AI Status

Logs

---

# COMPONENTS

Reusable Components

Button

Card

Modal

Dialog

Dropdown

Table

Pagination

Chart Card

Stat Card

Navbar

Sidebar

Search Bar

Skeleton Loader

Toast

Error Boundary

Theme Switch

Avatar

Badge

Tooltip

Breadcrumb

No duplicated UI.

---

# STATE MANAGEMENT

TanStack Query

Server State

React Context

Authentication

Theme

Organization

Avoid Redux.

---

# API CLIENT

Create centralized

api.ts

Use

Axios

Automatically

Attach JWT

Refresh Tokens

Retry

Handle Errors

Redirect on Unauthorized

---

# ERROR HANDLING

Display

Toast Notifications

Validation Messages

Empty States

Network Errors

Retry Button

404 Page

500 Page

---

# LOADING STATES

Every page must include

Skeleton Loader

Button Loading

Table Loading

Chart Loading

No blank screens.

---

# RESPONSIVENESS

Desktop

Laptop

Tablet

Mobile

Sidebar collapses automatically.

Tables become cards on mobile.

Charts resize automatically.

---

# ACCESSIBILITY

Keyboard Navigation

ARIA Labels

High Contrast

Screen Reader Support

Visible Focus

Proper Semantic HTML

---

# ANIMATIONS

Use Framer Motion.

Animate

Cards

Charts

Sidebar

Dialogs

Route Transitions

Hover Effects

Keep animations subtle.

---

# PERFORMANCE

Lazy Load Routes

Code Splitting

Memoization

Virtualized Tables

Image Optimization

Avoid unnecessary re-renders.

---

# TESTING

Unit Tests

Component Tests

Page Tests

API Tests

Playwright

Critical Flows

Login

Create URL

Redirect

Analytics

Prediction

Coverage

80%+

---

# DEFINITION OF DONE

Frontend complete when

✓ Authentication works

✓ Dashboard complete

✓ URL management complete

✓ Analytics complete

✓ AI pages complete

✓ Responsive

✓ Dark Mode

✓ Skeleton loaders

✓ Error handling

✓ Accessibility

✓ Tests passing

✓ Lighthouse Score >90

✓ Fully integrated with backend APIs

The frontend should look like a polished SaaS product that could be shown to recruiters, hiring managers, or investors.
import { Spin, Alert, Tag } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';
import { useHealth } from '../hooks/useHealth';

export default function Home() {
  const health = useHealth();

  return (
    <main className="app-shell">
      <section className="hero">
        <div>
          <p className="eyebrow">PapersAgent</p>
          <h1>Frontend and backend are wired together.</h1>
          <p className="lede">
            React talks to the Gin API through the Vite development proxy.
          </p>
        </div>

        <div className="status-panel" aria-live="polite">
          <span className="label">Backend health</span>

          {health.status === 'loading' && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <Spin size="small" />
              <strong>Checking...</strong>
            </div>
          )}

          {health.status === 'ready' && (
            <>
              <Tag
                icon={<CheckCircleOutlined />}
                color="success"
                style={{ alignSelf: 'flex-start' }}
              >
                {health.data.status}
              </Tag>
              <span>{health.data.service}</span>
            </>
          )}

          {health.status === 'error' && (
            <>
              <Tag
                icon={<CloseCircleOutlined />}
                color="error"
                style={{ alignSelf: 'flex-start' }}
              >
                Unavailable
              </Tag>
              <Alert
                type="error"
                message={health.message}
                style={{ marginTop: 4 }}
              />
            </>
          )}
        </div>
      </section>
    </main>
  );
}

import { useState } from 'react';
import {
  Card,
  Descriptions,
  Button,
  Input,
  Form,
  Alert,
  Space,
  Tag,
  Typography,
} from 'antd';
import { EditOutlined, SaveOutlined, CloseOutlined } from '@ant-design/icons';
import { useAuth } from '../hooks/useAuth';
import type { UpdateProfileRequest } from '../types';

const { Title } = Typography;

export default function Profile() {
  const { user, updateProfile } = useAuth();
  const [editing, setEditing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [form] = Form.useForm();

  if (!user) return null;

  const handleEdit = () => {
    form.setFieldsValue({ username: user.username, email: user.email });
    setEditing(true);
    setError(null);
    setSuccess(null);
  };

  const handleCancel = () => {
    setEditing(false);
    setError(null);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      setLoading(true);
      setError(null);

      const req: UpdateProfileRequest = {};
      if (values.username !== user.username) req.username = values.username;
      if (values.email !== user.email) req.email = values.email;

      if (Object.keys(req).length === 0) {
        setEditing(false);
        return;
      }

      await updateProfile(req);
      setSuccess('个人信息更新成功');
      setEditing(false);
    } catch (err) {
      if (err instanceof Error && 'errorFields' in err === false) {
        setError(err.message);
      }
      // form validation errors are shown inline by antd
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ maxWidth: 640, margin: '0 auto' }}>
      <Title level={3} style={{ marginBottom: 24 }}>
        个人信息
      </Title>

      {error && (
        <Alert type="error" message={error} style={{ marginBottom: 16 }} closable onClose={() => setError(null)} />
      )}
      {success && (
        <Alert type="success" message={success} style={{ marginBottom: 16 }} closable onClose={() => setSuccess(null)} />
      )}

      <Card>
        {editing ? (
          <Form form={form} layout="vertical">
            <Form.Item
              name="username"
              label="用户名"
              rules={[
                { required: true, message: '请输入用户名' },
                { min: 3, message: '用户名至少 3 个字符' },
              ]}
            >
              <Input />
            </Form.Item>
            <Form.Item
              name="email"
              label="邮箱"
              rules={[
                { required: true, message: '请输入邮箱' },
                { type: 'email', message: '请输入有效的邮箱地址' },
              ]}
            >
              <Input />
            </Form.Item>
            <Space>
              <Button
                type="primary"
                icon={<SaveOutlined />}
                loading={loading}
                onClick={handleSave}
              >
                保存
              </Button>
              <Button icon={<CloseOutlined />} onClick={handleCancel}>
                取消
              </Button>
            </Space>
          </Form>
        ) : (
          <>
            <Descriptions column={2} bordered>
              <Descriptions.Item label="用户名">{user.username}</Descriptions.Item>
              <Descriptions.Item label="角色">
                <Tag color={user.role === 'admin' ? 'gold' : 'blue'}>
                  {user.role === 'admin' ? '管理员' : '普通用户'}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="邮箱" span={2}>{user.email}</Descriptions.Item>
              <Descriptions.Item label="注册时间" span={2}>
                {new Date(user.created_at).toLocaleString('zh-CN')}
              </Descriptions.Item>
            </Descriptions>

            <Button
              type="primary"
              icon={<EditOutlined />}
              onClick={handleEdit}
              style={{ marginTop: 16 }}
            >
              编辑信息
            </Button>
          </>
        )}
      </Card>
    </div>
  );
}

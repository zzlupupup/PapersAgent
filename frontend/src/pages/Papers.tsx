import { Empty, Typography } from 'antd';
import { FileTextOutlined } from '@ant-design/icons';

const { Title, Paragraph } = Typography;

export default function Papers() {
  return (
    <div
      style={{
        display: 'grid',
        placeItems: 'center',
        minHeight: 'calc(100vh - 152px)',
      }}
    >
      <Empty
        image={<FileTextOutlined style={{ fontSize: 80, color: '#bfbfbf' }} />}
        description={
          <>
            <Title level={4}>论文管理</Title>
            <Paragraph type="secondary">
              论文搜索、浏览和管理功能即将上线，敬请期待。
            </Paragraph>
          </>
        }
      />
    </div>
  );
}

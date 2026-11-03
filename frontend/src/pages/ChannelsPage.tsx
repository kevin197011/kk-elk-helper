// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useState } from 'react';
import { Table, Tag, Button, Space, Typography, Tooltip, App } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  PlayCircleOutlined,
  StarOutlined,
  StarFilled,
  LoadingOutlined,
  ExclamationCircleOutlined,
} from '@ant-design/icons';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { channelApi, Channel } from '../services/api';
import ChannelEditDialog from '../components/ChannelEditDialog';
import PageHeader from '../components/PageHeader';

const { Text } = Typography;

const typeLabel: Record<string, string> = {
  lark: '飞书',
  teams: 'Teams',
};

export default function ChannelsPage() {
  const queryClient = useQueryClient();
  const { message, modal } = App.useApp();
  const [editModalOpen, setEditModalOpen] = useState(false);
  const [selectedConfig, setSelectedConfig] = useState<Channel | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ['channels'],
    queryFn: () => channelApi.getAll().then((res) => res.data.data),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => channelApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['channels'] });
      message.success('删除成功');
    },
    onError: (error: any) => {
      message.error(error?.response?.data?.error || '删除失败');
    },
  });

  const testMutation = useMutation({
    mutationFn: (id: number) => channelApi.test(id),
    onSuccess: (resp) => {
      queryClient.invalidateQueries({ queryKey: ['channels'] });
      if (resp.data.success) {
        message.success('连接测试成功');
      } else {
        message.error(resp.data.error || '连接测试失败');
      }
    },
    onError: () => {
      message.error('测试失败');
    },
  });

  const setDefaultMutation = useMutation({
    mutationFn: (id: number) => channelApi.setDefault(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['channels'] });
      message.success('已设置为默认渠道');
    },
    onError: () => {
      message.error('设置失败');
    },
  });

  const handleDelete = (config: Channel) => {
    modal.confirm({
      title: '确认删除',
      icon: <ExclamationCircleOutlined />,
      content: `确定要删除通知渠道 "${config.name}" 吗？如果有规则使用此渠道，将无法删除。`,
      okText: '确认删除',
      okType: 'danger',
      cancelText: '取消',
      onOk: () => deleteMutation.mutateAsync(config.id),
    });
  };

  const columns: ColumnsType<Channel> = [
    { title: 'ID', dataIndex: 'id', width: 70 },
    {
      title: '名称',
      dataIndex: 'name',
      render: (name: string) => <Text strong>{name}</Text>,
    },
    {
      title: '类型',
      dataIndex: 'type',
      width: 100,
      render: (t: string) => <Tag>{typeLabel[t] || t}</Tag>,
    },
    {
      title: 'Webhook URL',
      dataIndex: 'webhook_url',
      ellipsis: true,
      render: (url: string) => (
        <Tooltip title={url}>
          <Text code style={{ maxWidth: 280, display: 'inline-block' }}>
            {url}
          </Text>
        </Tooltip>
      ),
    },
    {
      title: '引用',
      dataIndex: 'usage_count',
      width: 70,
      render: (n?: number) => n ?? 0,
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      width: 90,
      render: (enabled: boolean) => (
        <Tag color={enabled ? 'success' : 'default'}>{enabled ? '启用' : '禁用'}</Tag>
      ),
    },
    {
      title: '测试',
      dataIndex: 'test_status',
      width: 90,
      render: (status: string) => (
        <Tag color={status === 'success' ? 'success' : status === 'failed' ? 'error' : 'default'}>
          {status === 'success' ? '成功' : status === 'failed' ? '失败' : '未测'}
        </Tag>
      ),
    },
    {
      title: '默认',
      dataIndex: 'is_default',
      width: 70,
      render: (isDefault: boolean) =>
        isDefault ? <StarFilled style={{ color: '#faad14' }} /> : <StarOutlined style={{ color: '#d9d9d9' }} />,
    },
    {
      title: '操作',
      width: 180,
      render: (_, record) => (
        <Space>
          <Tooltip title="测试连接">
            <Button
              type="text"
              icon={testMutation.isPending ? <LoadingOutlined /> : <PlayCircleOutlined />}
              onClick={() => testMutation.mutate(record.id)}
              loading={testMutation.isPending}
            />
          </Tooltip>
          {!record.is_default && (
            <Tooltip title="设为默认">
              <Button type="text" icon={<StarOutlined />} onClick={() => setDefaultMutation.mutate(record.id)} />
            </Tooltip>
          )}
          <Tooltip title="编辑">
            <Button
              type="text"
              icon={<EditOutlined />}
              onClick={() => {
                setSelectedConfig(record);
                setEditModalOpen(true);
              }}
            />
          </Tooltip>
          <Tooltip title="删除">
            <Button type="text" danger icon={<DeleteOutlined />} onClick={() => handleDelete(record)} />
          </Tooltip>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <PageHeader
        title="通知渠道"
        description="管理飞书 / Microsoft Teams Webhook 通知渠道。"
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setSelectedConfig(null);
              setEditModalOpen(true);
            }}
          >
            新建渠道
          </Button>
        }
      />

      <Table
        columns={columns}
        dataSource={data || []}
        rowKey="id"
        loading={isLoading}
        pagination={false}
        locale={{ emptyText: '暂无渠道，点击「新建渠道」添加' }}
      />

      <ChannelEditDialog
        open={editModalOpen}
        onOpenChange={setEditModalOpen}
        config={selectedConfig}
        onSuccess={() => {
          setEditModalOpen(false);
          queryClient.invalidateQueries({ queryKey: ['channels'] });
        }}
      />
    </div>
  );
}

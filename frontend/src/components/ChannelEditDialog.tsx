// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { useEffect } from 'react';
import { Modal, Form, Input, Switch, Select, App } from 'antd';
import { useMutation } from '@tanstack/react-query';
import { channelApi, Channel } from '../services/api';

const { TextArea } = Input;

interface ChannelEditDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  config?: Channel | null;
  onSuccess?: () => void;
}

export default function ChannelEditDialog({
  open,
  onOpenChange,
  config,
  onSuccess,
}: ChannelEditDialogProps) {
  const { message } = App.useApp();
  const [form] = Form.useForm();
  const isEdit = !!config;

  useEffect(() => {
    if (!open) return;
    if (config) {
      form.setFieldsValue(config);
    } else {
      form.resetFields();
      form.setFieldsValue({ type: 'lark', enabled: true, is_default: false });
    }
  }, [config, form, open]);

  const createMutation = useMutation({
    mutationFn: (data: Partial<Channel>) => channelApi.create(data),
    onSuccess: () => {
      message.success('创建成功');
      onSuccess?.();
    },
    onError: (error: any) => {
      message.error(error?.response?.data?.error || '创建失败');
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Channel> }) => channelApi.update(id, data),
    onSuccess: () => {
      message.success('更新成功');
      onSuccess?.();
    },
    onError: (error: any) => {
      message.error(error?.response?.data?.error || '更新失败');
    },
  });

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      if (isEdit && config) {
        updateMutation.mutate({ id: config.id, data: values });
      } else {
        createMutation.mutate(values);
      }
    } catch {
      // validation failed
    }
  };

  return (
    <Modal
      title={isEdit ? '编辑通知渠道' : '新建通知渠道'}
      open={open}
      onCancel={() => onOpenChange(false)}
      onOk={handleSubmit}
      confirmLoading={createMutation.isPending || updateMutation.isPending}
      okText="保存"
      cancelText="取消"
      width={600}
      destroyOnClose
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={{ enabled: true, is_default: false, type: 'lark' }}
        style={{ marginTop: 16 }}
      >
        <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
          <Input placeholder="例如：生产环境 Teams" />
        </Form.Item>

        <Form.Item name="type" label="类型" rules={[{ required: true, message: '请选择类型' }]}>
          <Select
            options={[
              { value: 'lark', label: '飞书 / Lark' },
              { value: 'teams', label: 'Microsoft Teams' },
            ]}
          />
        </Form.Item>

        <Form.Item
          name="webhook_url"
          label="Webhook URL"
          rules={[{ required: true, message: '请输入 Webhook URL' }]}
          extra="飞书机器人或 Teams Incoming Webhook / Workflows URL"
        >
          <Input placeholder="https://..." />
        </Form.Item>

        <Form.Item name="description" label="描述">
          <TextArea rows={2} placeholder="可选" />
        </Form.Item>

        <Form.Item name="enabled" label="启用" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item name="is_default" label="设为默认" valuePropName="checked">
          <Switch />
        </Form.Item>
      </Form>
    </Modal>
  );
}

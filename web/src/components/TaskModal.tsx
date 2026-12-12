import React, { useEffect } from 'react'
import { Modal, Form, Input, Select, InputNumber, Divider } from 'antd'
import type { Task } from '../types'

interface Props {
  open: boolean
  onClose: () => void
  onSubmit: (values: any) => void
  strategies: { code: string; name: string }[]
  sectors: { id: number; name: string }[]
  editing?: Task | null
}

export default function TaskModal({ open, onClose, onSubmit, strategies, editing }: Props) {
  const [form] = Form.useForm()

  useEffect(() => {
    if (open && editing) {
      form.setFieldsValue({
        name: editing.name,
        description: editing.description,
        strategy_id: editing.strategy_id,
        kline_level: editing.kline_level ?? "day",
        stock_scope: editing.stock_scope ?? "all",
        target_stocks: editing.target_stocks ?? "",
        min_score: editing.min_score ?? 0,
        top_n: editing.top_n ?? 0,
        cron_expr: editing.cron_expr ?? "0 10 * * *",
      })
    }
    if (open && !editing) {
      form.resetFields()
    }
  }, [open, editing])

  const handleSubmit = async () => {
    const values = await form.validateFields()
    onSubmit({
      name: values.name,
      description: values.description || '',
      strategy_id: values.strategy_id,
      strategy_name: strategies.find((s) => s.code === values.strategy_id)?.name || values.strategy_id,
      kline_level: values.kline_level ?? "day",
      stock_scope: values.stock_scope ?? "all",
      target_stocks: values.target_stocks ?? "",
      min_score: values.min_score ?? 0,
      top_n: values.top_n ?? 0,
      cron_expr: values.cron_expr ?? "0 10 * * *",
    })
    form.resetFields()
    onClose()
  }

  return (
    <Modal
      title={editing ? '编辑选股任务' : '新建选股任务'}
      open={open}
      onOk={handleSubmit}
      onCancel={onClose}
      okText={editing ? '保存' : '创建'}
      cancelText="取消"
      destroyOnClose
    >
      <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
        <Form.Item name="name" label="任务名称" rules={[{ required: true, message: '请输入任务名称' }]}>
          <Input placeholder="输入任务名称" />
        </Form.Item>
        <Form.Item name="description" label="任务描述">
          <Input placeholder="输入任务描述" />
        </Form.Item>
        <Form.Item name="strategy_id" label="策略" rules={[{ required: true, message: '请选择策略' }]}>
          <Select placeholder="选择策略">
            {strategies.map((s) => (
              <Select.Option key={s.code} value={s.code}>{s.name}</Select.Option>
            ))}
          </Select>
        </Form.Item>
        <Form.Item name="kline_level" label="K线周期" initialValue="day">
          <Select placeholder="选择K线周期">
            <Select.Option value="1min">1分钟</Select.Option>
            <Select.Option value="5min">5分钟</Select.Option>
            <Select.Option value="30min">30分钟</Select.Option>
            <Select.Option value="day">1天</Select.Option>
            <Select.Option value="week">1周</Select.Option>
            <Select.Option value="month">1月</Select.Option>
          </Select>
        </Form.Item>
        <Form.Item name="stock_scope" label="选股范围" initialValue="all">
          <Select>
            <Select.Option value="all">全市场（沪深港）</Select.Option>
            <Select.Option value="shsz">沪深</Select.Option>
            <Select.Option value="hk">港股</Select.Option>
            <Select.Option value="watchlist">自选列表</Select.Option>
            <Select.Option value="targets">指定股票</Select.Option>
          </Select>
        </Form.Item>
        <Form.Item noStyle shouldUpdate={(prev, cur) => prev.stock_scope !== cur.stock_scope}>
          {({ getFieldValue }) =>
            getFieldValue("stock_scope") === "targets" ? (
              <Form.Item name="target_stocks" label="指定股票代码">
                <Input.TextArea rows={2} placeholder='[600519.SH,000001.SZ]' />
              </Form.Item>
            ) : null
          }
        </Form.Item>
        <Form.Item name="cron_expr" label="调度周期" initialValue="0 10 * * *"
          rules={[{ required: true, message: "请输入cron表达式" }]}>
          <Input placeholder="0 10 * * * (每天早上10点)" />
        </Form.Item>
        <Divider plain>高级配置</Divider>
        <Form.Item name="min_score" label="最低分数阈值" initialValue={0}>
          <InputNumber min={0} max={1} step={0.05} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="top_n" label="取前N个信号" initialValue={0}>
          <InputNumber min={0} max={100} style={{ width: '100%' }} />
        </Form.Item>
      </Form>
    </Modal>
  )
}

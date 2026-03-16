/*
Copyright (C) 2025 QuantumNous
*/

import React, { useEffect, useRef } from 'react';
import { Modal, Form, Input, InputNumber, Select, Toast } from '@douyinfe/semi-ui';
import { API } from '../../../helpers';

const { TextArea } = Input;

const EditRoutingRuleModal = ({ visible, editingRule, onClose, onSuccess }) => {
  const formRef = useRef();

  useEffect(() => {
    if (visible && formRef.current) {
      if (editingRule) {
        formRef.current.setValues({
          ...editingRule,
          conditions: JSON.stringify(editingRule.conditions, null, 2),
          actions: JSON.stringify(editingRule.actions, null, 2),
        });
      } else {
        formRef.current.reset();
        formRef.current.setValues({
          status: 1,
          priority: 0,
          conditions: JSON.stringify({}, null, 2),
          actions: JSON.stringify({}, null, 2),
        });
      }
    }
  }, [visible, editingRule]);

  const handleSave = async () => {
    try {
      const values = await formRef.current.validate();

      // 解析JSON
      let conditions, actions;
      try {
        conditions = JSON.parse(values.conditions);
        actions = JSON.parse(values.actions);
      } catch (e) {
        Toast.error('JSON格式错误');
        return;
      }

      const data = {
        ...values,
        conditions,
        actions,
      };

      if (editingRule) {
        data.id = editingRule.id;
      }

      const url = '/api/routing-rules';
      const method = editingRule ? 'put' : 'post';

      const res = await API[method](url, data);

      if (res.data.success) {
        Toast.success(editingRule ? '更新成功' : '创建成功');
        onClose();
        onSuccess();
      } else {
        Toast.error(res.data.message || '保存失败');
      }
    } catch (error) {
      if (error.message) {
        Toast.error('保存失败: ' + error.message);
      }
    }
  };

  return (
    <Modal
      title={editingRule ? '编辑规则' : '新建规则'}
      visible={visible}
      onOk={handleSave}
      onCancel={onClose}
      style={{ width: 800 }}
    >
      <Form getFormApi={(formApi) => formRef.current = formApi} labelPosition='left' labelWidth={100}>
        <Form.Input
          field='name'
          label='规则名称'
          rules={[{ required: true, message: '请输入规则名称' }]}
        />
        <Form.TextArea
          field='description'
          label='描述'
          rows={2}
        />
        <Form.InputNumber
          field='priority'
          label='优先级'
          rules={[{ required: true, message: '请输入优先级' }]}
          style={{ width: '100%' }}
        />
        <Form.Select
          field='status'
          label='状态'
          rules={[{ required: true, message: '请选择状态' }]}
          style={{ width: '100%' }}
        >
          <Select.Option value={1}>启用</Select.Option>
          <Select.Option value={2}>禁用</Select.Option>
        </Form.Select>
        <Form.TextArea
          field='conditions'
          label='条件 (JSON)'
          rules={[{ required: true, message: '请输入条件' }]}
          rows={6}
          placeholder='{"models": ["gpt-4*"], "user_groups": ["vip"]}'
        />
        <Form.TextArea
          field='actions'
          label='动作 (JSON)'
          rules={[{ required: true, message: '请输入动作' }]}
          rows={6}
          placeholder='{"target_groups": ["default"], "priority": 10}'
        />
      </Form>
    </Modal>
  );
};

export default EditRoutingRuleModal;

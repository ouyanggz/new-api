/*
Copyright (C) 2025 QuantumNous
*/

import React, { useState, useEffect } from 'react';
import { Button, Space, Popconfirm, Tag, Toast } from '@douyinfe/semi-ui';
import { IconPlus, IconEdit, IconDelete, IconRefresh } from '@douyinfe/semi-icons';
import CardTable from '../../common/ui/CardTable';
import { API } from '../../../helpers';
import EditRoutingRuleModal from './EditRoutingRuleModal';

const RoutingRulesTable = () => {
  const [rules, setRules] = useState([]);
  const [loading, setLoading] = useState(false);
  const [showEdit, setShowEdit] = useState(false);
  const [editingRule, setEditingRule] = useState(null);

  // 加载规则列表
  const loadRules = async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/routing-rules');
      if (res.data.success) {
        setRules(res.data.data || []);
      } else {
        Toast.error(res.data.message || '加载失败');
      }
    } catch (error) {
      Toast.error('加载失败: ' + error.message);
    }
    setLoading(false);
  };

  useEffect(() => {
    loadRules();
  }, []);

  // 打开编辑对话框
  const handleEdit = (rule = null) => {
    setEditingRule(rule);
    setShowEdit(true);
  };

  // 关闭编辑对话框
  const handleCloseEdit = () => {
    setShowEdit(false);
    setEditingRule(null);
  };

  // 删除规则
  const handleDelete = async (id) => {
    try {
      const res = await API.delete(`/api/routing-rules/${id}`);
      if (res.data.success) {
        Toast.success('删除成功');
        loadRules();
      } else {
        Toast.error(res.data.message || '删除失败');
      }
    } catch (error) {
      Toast.error('删除失败: ' + error.message);
    }
  };

  // 刷新缓存
  const handleRefreshCache = async () => {
    try {
      const res = await API.post('/api/routing-rules/refresh-cache');
      if (res.data.success) {
        Toast.success('缓存刷新成功');
      } else {
        Toast.error(res.data.message || '刷新失败');
      }
    } catch (error) {
      Toast.error('刷新失败: ' + error.message);
    }
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
    },
    {
      title: '规则名称',
      dataIndex: 'name',
      width: 200,
    },
    {
      title: '描述',
      dataIndex: 'description',
      width: 250,
      render: (text) => text || '-',
    },
    {
      title: '优先级',
      dataIndex: 'priority',
      width: 100,
      sorter: (a, b) => a.priority - b.priority,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status) => (
        <Tag color={status === 1 ? 'green' : 'red'}>
          {status === 1 ? '启用' : '禁用'}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_time',
      width: 180,
      render: (time) => time ? new Date(time * 1000).toLocaleString() : '-',
    },
    {
      title: '操作',
      width: 150,
      render: (_, record) => (
        <Space>
          <Button
            size='small'
            icon={<IconEdit />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title='确定删除此规则吗?'
            onConfirm={() => handleDelete(record.id)}
          >
            <Button
              size='small'
              type='danger'
              icon={<IconDelete />}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <>
      <EditRoutingRuleModal
        visible={showEdit}
        editingRule={editingRule}
        onClose={handleCloseEdit}
        onSuccess={loadRules}
      />

      <div className='flex justify-between items-center mb-4'>
        <h2 className='text-xl font-bold'>路由规则管理</h2>
        <Space>
          <Button
            icon={<IconRefresh />}
            onClick={handleRefreshCache}
          >
            刷新缓存
          </Button>
          <Button
            theme='solid'
            icon={<IconPlus />}
            onClick={() => handleEdit()}
          >
            新建规则
          </Button>
        </Space>
      </div>

      <CardTable
        columns={columns}
        dataSource={rules}
        loading={loading}
        pagination={{
          currentPage: 1,
          pageSize: 10,
          total: rules.length,
        }}
        rowKey='id'
      />
    </>
  );
};

export default RoutingRulesTable;

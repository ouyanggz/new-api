/*
Copyright (C) 2025 QuantumNous
*/

import React, { useState, useEffect } from 'react';
import { Button, Space, Popconfirm, Tag, Toast } from '@douyinfe/semi-ui';
import { IconPlus, IconEdit, IconDelete, IconRefresh } from '@douyinfe/semi-icons';
import CardTable from '../../common/ui/CardTable';
import { API } from '../../../helpers';
import EditTokenLimitModal from './EditTokenLimitModal';

const TokenConsumptionLimitsTable = () => {
  const [limits, setLimits] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingLimit, setEditingLimit] = useState(null);

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: '优先级',
      dataIndex: 'priority',
      key: 'priority',
      width: 100,
      sorter: (a, b) => a.priority - b.priority,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status) => (
        <Tag color={status === 1 ? 'green' : 'red'}>
          {status === 1 ? '启用' : '禁用'}
        </Tag>
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      render: (_, record) => (
        <Space>
          <Button
            theme='light'
            type='primary'
            size='small'
            icon={<IconEdit />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title='确定删除此限流规则吗？'
            onConfirm={() => handleDelete(record.id)}
            okText='确定'
            cancelText='取消'
          >
            <Button
              theme='light'
              type='danger'
              size='small'
              icon={<IconDelete />}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const loadLimits = async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/token-consumption-limits');
      if (res.data.success) {
        setLimits(res.data.data || []);
      } else {
        Toast.error(res.data.message || '加载失败');
      }
    } catch (error) {
      Toast.error('加载失败: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadLimits();
  }, []);

  const handleCreate = () => {
    setEditingLimit(null);
    setModalVisible(true);
  };

  const handleEdit = (limit) => {
    setEditingLimit(limit);
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    try {
      const res = await API.delete(`/api/token-consumption-limits/${id}`);
      if (res.data.success) {
        Toast.success('删除成功');
        loadLimits();
      } else {
        Toast.error(res.data.message || '删除失败');
      }
    } catch (error) {
      Toast.error('删除失败: ' + error.message);
    }
  };

  const handleRefreshCache = async () => {
    try {
      const res = await API.post('/api/token-consumption-limits/refresh-cache');
      if (res.data.success) {
        Toast.success('缓存刷新成功');
      } else {
        Toast.error(res.data.message || '刷新失败');
      }
    } catch (error) {
      Toast.error('刷新失败: ' + error.message);
    }
  };

  const handleModalClose = () => {
    setModalVisible(false);
    setEditingLimit(null);
  };

  const handleModalSuccess = () => {
    loadLimits();
  };

  return (
    <>
      <CardTable
        title='Token消耗限流规则'
        subTitle='管理基于Token消耗量的限流规则'
        columns={columns}
        dataSource={limits}
        loading={loading}
        rowKey='id'
        headerButtons={
          <Space>
            <Button
              theme='solid'
              type='primary'
              icon={<IconPlus />}
              onClick={handleCreate}
            >
              新建规则
            </Button>
            <Button
              icon={<IconRefresh />}
              onClick={handleRefreshCache}
            >
              刷新缓存
            </Button>
          </Space>
        }
      />
      <EditTokenLimitModal
        visible={modalVisible}
        editingLimit={editingLimit}
        onClose={handleModalClose}
        onSuccess={handleModalSuccess}
      />
    </>
  );
};

export default TokenConsumptionLimitsTable;

import { describe, expect, it } from 'vitest';
import { CONTACT } from '../config/store';
import {
  STORE_WHATSAPP_NUMBER,
  toStoreWhatsAppUrl,
  buildWhatsAppOrderUrl,
  formatWhatsAppCartMessage,
  buildWhatsAppCartUrl,
} from './whatsapp';
import type { CartItem, Order } from '../types/index';

describe('order WhatsApp links', () => {
  it('uses the same number as the Chat with us button', () => {
    expect(CONTACT.whatsappUrl).toBe(`https://wa.me/${STORE_WHATSAPP_NUMBER}`);
  });

  it('replaces the number the server sent and keeps its message', () => {
    expect(toStoreWhatsAppUrl('https://wa.me/94766611606?text=Hello%20Imanya')).toBe(
      `https://wa.me/${STORE_WHATSAPP_NUMBER}?text=Hello%20Imanya`
    );
    expect(toStoreWhatsAppUrl(undefined)).toBe('');
  });

  it('builds new order links with the shop number', () => {
    const order = { order_number: 'ORD-1', items: [], total_amount: 0, store_whatsapp_number: '94766611606' } as unknown as Order;
    expect(buildWhatsAppOrderUrl(order).startsWith(`https://wa.me/${STORE_WHATSAPP_NUMBER}?text=`)).toBe(true);
  });
});

describe('direct WhatsApp cart checkout', () => {
  const sampleItems: CartItem[] = [
    {
      id: 'item-1',
      product_id: 'prod-1',
      product_name: 'Gift Box',
      product_sku: 'IMG001',
      quantity: 2,
      unit_price: 1500,
      subtotal: 3000,
      available_stock: 10,
      min_order_quantity: 1,
    } as CartItem,
    {
      id: 'item-2',
      product_id: 'prod-2',
      product_name: 'Ribbon Pack',
      product_sku: 'IMG002',
      quantity: 1,
      unit_price: 2000,
      subtotal: 2000,
      available_stock: 5,
      min_order_quantity: 1,
    } as CartItem,
  ];

  it('formats cart items into the required WhatsApp order message', () => {
    const msg = formatWhatsAppCartMessage(sampleItems, 5000);
    expect(msg).toContain('Hello Imanya Fancy Goods Team!');
    expect(msg).toContain('1. Product: Gift Box');
    expect(msg).toContain('   Item Code: IMG001');
    expect(msg).toContain('   Quantity: 2');
    expect(msg).toContain('   Unit Price: Rs. 1,500');
    expect(msg).toContain('   Subtotal: Rs. 3,000');
    expect(msg).toContain('2. Product: Ribbon Pack');
    expect(msg).toContain('   Item Code: IMG002');
    expect(msg).toContain('Total Amount: Rs. 5,000');
  });

  it('builds a URL-encoded WhatsApp link to the official store number', () => {
    const url = buildWhatsAppCartUrl(sampleItems, 5000);
    expect(url.startsWith(`https://wa.me/${STORE_WHATSAPP_NUMBER}?text=`)).toBe(true);
    expect(decodeURIComponent(url.split('?text=')[1])).toContain('Total Amount: Rs. 5,000');
  });
});

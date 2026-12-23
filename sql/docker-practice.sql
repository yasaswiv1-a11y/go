--
-- PostgreSQL database dump
--

\restrict 5FtBfqTD1YeqpZpqezQPyv2Xrbyf4fHtDThSEhbKjESbo8YBNNluJFXPnIe91O0

-- Dumped from database version 17.12 (Debian 17.12-1.pgdg13+1)
-- Dumped by pg_dump version 17.12 (Debian 17.12-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: practice; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA practice;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: customers; Type: TABLE; Schema: practice; Owner: -
--

CREATE TABLE practice.customers (
    customer_id integer NOT NULL,
    name text NOT NULL,
    city text NOT NULL
);


--
-- Name: customers_customer_id_seq; Type: SEQUENCE; Schema: practice; Owner: -
--

ALTER TABLE practice.customers ALTER COLUMN customer_id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME practice.customers_customer_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: orders; Type: TABLE; Schema: practice; Owner: -
--

CREATE TABLE practice.orders (
    order_id integer NOT NULL,
    customer_id integer,
    amount numeric(10,2) NOT NULL
);


--
-- Name: orders_order_id_seq; Type: SEQUENCE; Schema: practice; Owner: -
--

ALTER TABLE practice.orders ALTER COLUMN order_id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME practice.orders_order_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Data for Name: customers; Type: TABLE DATA; Schema: practice; Owner: -
--

COPY practice.customers (customer_id, name, city) FROM stdin;
2	sam	paris
3	tim	london
4	jord	rome
1	alex	london
\.


--
-- Data for Name: orders; Type: TABLE DATA; Schema: practice; Owner: -
--

COPY practice.orders (order_id, customer_id, amount) FROM stdin;
3	2	15.00
4	3	80.00
1	1	35.00
2	1	50.00
\.


--
-- Name: customers_customer_id_seq; Type: SEQUENCE SET; Schema: practice; Owner: -
--

SELECT pg_catalog.setval('practice.customers_customer_id_seq', 4, true);


--
-- Name: orders_order_id_seq; Type: SEQUENCE SET; Schema: practice; Owner: -
--

SELECT pg_catalog.setval('practice.orders_order_id_seq', 4, true);


--
-- Name: customers customers_pkey; Type: CONSTRAINT; Schema: practice; Owner: -
--

ALTER TABLE ONLY practice.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (customer_id);


--
-- Name: orders orders_pkey; Type: CONSTRAINT; Schema: practice; Owner: -
--

ALTER TABLE ONLY practice.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (order_id);


--
-- Name: orders_customer_idx; Type: INDEX; Schema: practice; Owner: -
--

CREATE INDEX orders_customer_idx ON practice.orders USING btree (customer_id);


--
-- Name: orders orders_customer_id_fkey; Type: FK CONSTRAINT; Schema: practice; Owner: -
--

ALTER TABLE ONLY practice.orders
    ADD CONSTRAINT orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES practice.customers(customer_id);


--
-- PostgreSQL database dump complete
--

\unrestrict 5FtBfqTD1YeqpZpqezQPyv2Xrbyf4fHtDThSEhbKjESbo8YBNNluJFXPnIe91O0


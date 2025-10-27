from airflow import DAG
from airflow.operators.python import PythonOperator
from datetime import datetime, timedelta
import psycopg2
from clickhouse_driver import Client

def transfer_data():
    # Подключение к CRM
    crm_conn = psycopg2.connect(
        host="crm_db:5444",
        database="crm_db",
        user="crm_user",
        password="crm_password"
    )
    
    # Подключение к TLM
    tlm_conn = psycopg2.connect(
        host="tlm_db:5445",
        database="tlm_db",
        user="tlm_user",
        password="tlm_password"
    )
    
    # Подключение к ClickHouse
    ch_client = Client(
        host='olap_db',
        user='default',
        password='',
        port=9431
    )
    
    # Запрос для объединения данных
    query = """
    SELECT 
        c.id as user_id,
        c.name,
        c.email,
        c.age::integer,
        c.gender,
        c.country,
        c.address,
        c.phone,
        e.prosthesis_type,
        e.muscle_group,
        e.signal_frequency::integer,
        e.signal_duration::integer,
        e.signal_amplitude,
        e.signal_time
    FROM customers c
    JOIN emg_sensor_data e ON c.id = e.user_id
    """
    
    # Выполнение запроса и перенос данных
    with crm_conn.cursor() as cur:
        cur.execute(query)
        rows = cur.fetchall()
        
        insert_query = """
        INSERT INTO reports_data (
            user_id, name, email, age, gender, country, address, phone,
            prosthesis_type, muscle_group, signal_frequency, signal_duration,
            signal_amplitude, signal_time
        ) VALUES
        """
        
        ch_client.execute(insert_query, rows)

default_args = {
    'owner': 'airflow',
    'depends_on_past': False,
    'start_date': datetime(2023, 1, 1),
    'retries': 1,
    'retry_delay': timedelta(minutes=1)
}

dag = DAG(
    'data_transfer',
    default_args=default_args,
    description='Перенос данных из CRM и TLM в ClickHouse',
    schedule_interval=timedelta(minutes=1),
    catchup=False
)

transfer_task = PythonOperator(
    task_id='transfer_data',
    python_callable=transfer_data,
    dag=dag
)
